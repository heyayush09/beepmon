package ingest

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/heyayush09/beepmon/internal/logger"
	"github.com/heyayush09/beepmon/internal/types"
)

const (
	VendorAlertmanager = "alertmanager"
	VendorCloudWatch   = "cloudwatch"
	VendorGCP          = "gcp"
	VendorAzure        = "azure"
)

// Match the payload to a known vendor schema
func detectAndParse(body []byte) ([]*types.NormalizedAlert, error) {
	// Parse into generic map first to check keys
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		logger.Error("Failed to parse JSON: %v", err)
		return nil, NewIngestError("unknown", "invalid_json", err)
	}

	// Prometheus Alertmanager
	// Must have "alerts" AND ("receiver" OR "status" OR "groupKey")
	if _, ok := data["alerts"]; ok {
		if _, hasReceiver := data["receiver"]; hasReceiver {
			return parseAlertmanager(data)
		}
		if _, hasStatus := data["status"]; hasStatus {
			return parseAlertmanager(data)
		}
		if _, hasGroup := data["groupKey"]; hasGroup {
			return parseAlertmanager(data)
		}
	}

	// AWS CloudWatch
	if src, ok := data["source"].(string); ok && src == "aws.cloudwatch" {
		norm, err := parseCloudWatch(data)
		if err != nil {
			return nil, err
		}
		return []*types.NormalizedAlert{norm}, nil
	}

	// Google Cloud Monitoring (GCP)
	if inc, ok := data["incident"].(map[string]interface{}); ok {
		if _, ok := inc["incident_id"]; ok {
			norm, err := parseGCP(data)
			if err != nil {
				return nil, err
			}
			return []*types.NormalizedAlert{norm}, nil
		}
	}

	// Azure Monitor
	if schema, ok := data["schemaId"].(string); ok && schema == "AzureMonitorCommonAlertSchema" {
		norm, err := parseAzure(data)
		if err != nil {
			return nil, err
		}
		return []*types.NormalizedAlert{norm}, nil
	}

	return nil, NewIngestError("unknown", "unknown_vendor", fmt.Errorf("unknown vendor payload"))
}

// -------------------------------------------------------------------------
// PROMETHEUS ALERTMANAGER
// -------------------------------------------------------------------------
func parseAlertmanager(data map[string]interface{}) ([]*types.NormalizedAlert, error) {
	rawAlerts, ok := data["alerts"].([]interface{})
	if !ok || len(rawAlerts) == 0 {
		return nil, NewIngestError(VendorAlertmanager, "no_alerts", fmt.Errorf("payload with no alerts"))
	}

	var results []*types.NormalizedAlert

	for _, raw := range rawAlerts {
		alertMap, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}

		// REQUIRED
		labels := getStringMap(alertMap, "labels")
		annotations := getStringMap(alertMap, "annotations")

		displayName := labels["alertname"]
		if displayName == "" {
			displayName = annotations["summary"]
		}
		if displayName == "" {
			displayName = annotations["description"]
		}
		if displayName == "" {
			displayName = "prometheus_alert"
		}

		statusStr, _ := alertMap["status"].(string)
		status := types.AlertStatusFiring
		if statusStr == "resolved" {
			status = types.AlertStatusResolved
		}

		startsAt := parseTime(alertMap["startsAt"])
		if startsAt.IsZero() {
			return nil, NewIngestError(VendorAlertmanager, "missing_starts_at", fmt.Errorf("missing startsAt in alert"))
		}

		desc := annotations["description"]
		if desc == "" {
			desc = annotations["summary"]
		}

		// Fingerprint
		fp := ""
		if f, ok := alertMap["fingerprint"].(string); ok && f != "" {
			fp = f
		} else {
			// sha256(sorted(all labels))
			fp = deterministicHash(sortedLabels(labels))
		}

		// CRITICAL: Guard against empty labels AND empty fingerprint
		if len(labels) == 0 && fp == deterministicHash("") {
			// If labels empty -> sortedLabels is "" -> deterministicHash returns hash of empty string.
			// If we rely on labels for identity and they are missing, we MUST fail.
			// If original payload fingerprint was missing, we calculated one.
			// If labels were empty, we calculated hash("").
			// We should check if we fell back to calculation AND labels were empty.
			return nil, NewIngestError(VendorAlertmanager, "identity_collision_risk", fmt.Errorf("alert has no labels and no fingerprint"))
		}

		norm := &types.NormalizedAlert{
			Vendor:      VendorAlertmanager,
			DisplayName: displayName,
			Status:      status,
			Description: desc,
			Labels:      labels,
			StartsAt:    startsAt,
			Fingerprint: fp,
			Severity:    labels["severity"],
			Annotations: annotations,
		}

		endsAt := parseTime(alertMap["endsAt"])
		if !endsAt.IsZero() {
			norm.EndsAt = &endsAt
		}

		results = append(results, norm)
	}

	if len(results) == 0 {
		return nil, NewIngestError(VendorAlertmanager, "no_valid_alerts", fmt.Errorf("no valid alerts extracted"))
	}
	return results, nil
}

// -------------------------------------------------------------------------
// AWS CLOUDWATCH
// -------------------------------------------------------------------------
func parseCloudWatch(data map[string]interface{}) (*types.NormalizedAlert, error) {
	detail, ok := data["detail"].(map[string]interface{})
	if !ok {
		return nil, NewIngestError(VendorCloudWatch, "missing_detail", fmt.Errorf("cloudwatch missing detail"))
	}

	stateVal, _ := getNestedString(detail, "state", "value")
	status := types.AlertStatusResolved
	if stateVal == "ALARM" {
		status = types.AlertStatusFiring
	}

	alarmName, _ := detail["alarmName"].(string)
	if alarmName == "" {
		return nil, NewIngestError(VendorCloudWatch, "missing_name", fmt.Errorf("missing alarmName"))
	}

	reason, _ := getNestedString(detail, "state", "reason")
	tsStr, _ := getNestedString(detail, "state", "timestamp")
	timestamp := parseTime(tsStr)
	if timestamp.IsZero() {
		return nil, NewIngestError(VendorCloudWatch, "missing_timestamp", fmt.Errorf("missing timestamp"))
	}

	region, _ := data["region"].(string)

	// Fingerprint: vendor + alarmName + region [+ sorted(metric dimensions) IF present]
	dims := extractCloudWatchDimensions(detail)

	// Primary identity = alarmName + region.
	fpKey := "cloudwatch" + alarmName + region

	sortedDims := sortedMap(dims)
	if len(dims) > 0 {
		fpKey += sortedDims
	} else {
		logger.Warn("CloudWatch alarm has no dimensions: %s %s", alarmName, region)
	}
	fp := deterministicHash(fpKey)

	// Create Labels: region + dimensions
	labels := make(map[string]string)
	labels["region"] = region
	for k, v := range dims {
		labels[k] = v
	}

	annotations := map[string]string{
		"reason": reason,
	}

	return &types.NormalizedAlert{
		Vendor:      VendorCloudWatch,
		DisplayName: alarmName,
		Status:      status,
		Description: reason,
		Labels:      labels,
		StartsAt:    timestamp,
		Fingerprint: fp,
		Annotations: annotations,
	}, nil
}

func extractCloudWatchDimensions(detail map[string]interface{}) map[string]string {
	dims := make(map[string]string)
	config, ok := detail["configuration"].(map[string]interface{})
	if !ok {
		return dims
	}
	metrics, ok := config["metrics"].([]interface{})
	if !ok {
		return dims
	}

	for _, m := range metrics {
		mMap, ok := m.(map[string]interface{})
		if !ok {
			continue
		}
		mStat, ok := mMap["metricStat"].(map[string]interface{})
		if !ok {
			continue
		}
		metric, ok := mStat["metric"].(map[string]interface{})
		if !ok {
			continue
		}
		dimensions, ok := metric["dimensions"].(map[string]interface{})
		if !ok {
			continue
		}

		for k, v := range dimensions {
			if s, ok := v.(string); ok {
				dims[k] = s
			}
		}
	}
	return dims
}

// -------------------------------------------------------------------------
// GOOGLE CLOUD MONITORING (GCP)
// -------------------------------------------------------------------------
func parseGCP(data map[string]interface{}) (*types.NormalizedAlert, error) {
	incident := data["incident"].(map[string]interface{})

	state, _ := incident["state"].(string)
	status := types.AlertStatusFiring
	if state == "closed" {
		status = types.AlertStatusResolved
	}

	policyName, _ := incident["policy_name"].(string)
	if policyName == "" {
		return nil, NewIngestError(VendorGCP, "missing_policy_name", fmt.Errorf("missing policy_name"))
	}

	desc, _ := incident["summary"].(string)
	startedAt := parseTime(incident["started_at"])
	if startedAt.IsZero() {
		return nil, NewIngestError(VendorGCP, "missing_started_at", fmt.Errorf("missing started_at"))
	}

	// Resource
	res, _ := incident["resource"].(map[string]interface{})
	resType, _ := res["type"].(string)
	resLabels := getStringMap(res, "labels")

	// Fingerprint: vendor + policy_name + resource.type + sorted(resource.labels)
	fpKey := "gcp" + policyName + resType + sortedMap(resLabels)
	fp := deterministicHash(fpKey)

	// All fields used MUST be persisted in labels
	labels := make(map[string]string)
	for k, v := range resLabels {
		labels[k] = v
	}
	labels["resource_type"] = resType

	return &types.NormalizedAlert{
		Vendor:      VendorGCP,
		DisplayName: policyName,
		Status:      status,
		Description: desc,
		Labels:      labels,
		StartsAt:    startedAt,
		Fingerprint: fp,
	}, nil
}

// -------------------------------------------------------------------------
// AZURE MONITOR
// -------------------------------------------------------------------------
func parseAzure(data map[string]interface{}) (*types.NormalizedAlert, error) {
	dataObj, _ := data["data"].(map[string]interface{})
	essentials, _ := dataObj["essentials"].(map[string]interface{})

	monitorCondition, _ := essentials["monitorCondition"].(string)
	status := types.AlertStatusFiring
	if monitorCondition == "Resolved" {
		status = types.AlertStatusResolved
	}

	alertRule, _ := essentials["alertRule"].(string)
	if alertRule == "" {
		return nil, NewIngestError(VendorAzure, "missing_alert_rule", fmt.Errorf("missing alertRule"))
	}

	desc, _ := essentials["description"].(string)
	severity, _ := essentials["severity"].(string)
	firedTime := parseTime(essentials["firedDateTime"])
	if firedTime.IsZero() {
		return nil, NewIngestError(VendorAzure, "missing_fired_time", fmt.Errorf("missing firedDateTime"))
	}

	// Fingerprint: vendor + alertRule + sorted(alertTargetIDs)
	targetIDs := []string{}
	if t, ok := essentials["alertTargetIDs"].([]interface{}); ok {
		for _, v := range t {
			if s, ok := v.(string); ok {
				targetIDs = append(targetIDs, s)
			}
		}
	}
	sort.Strings(targetIDs)

	fpKey := "azure" + alertRule + strings.Join(targetIDs, "|")
	fp := deterministicHash(fpKey)

	labels := make(map[string]string)
	labels["targets"] = strings.Join(targetIDs, "|") // Preserving raw list
	for i, id := range targetIDs {
		labels[fmt.Sprintf("target%d", i)] = id
	}

	return &types.NormalizedAlert{
		Vendor:      VendorAzure,
		DisplayName: alertRule,
		Status:      status,
		Description: desc,
		Severity:    severity,
		Labels:      labels,
		StartsAt:    firedTime,
		Fingerprint: fp,
	}, nil
}

// -------------------------------------------------------------------------
// HELPERS
// -------------------------------------------------------------------------

func deterministicHash(s string) string {
	h := sha256.New()
	h.Write([]byte(s))
	return fmt.Sprintf("%x", h.Sum(nil))
}

func getStringMap(parent map[string]interface{}, key string) map[string]string {
	out := make(map[string]string)
	if m, ok := parent[key].(map[string]interface{}); ok {
		for k, v := range m {
			if s, ok := v.(string); ok {
				out[k] = s
			} else {
				out[k] = fmt.Sprintf("%v", v)
			}
		}
	}
	return out
}

func getNestedString(parent map[string]interface{}, key1, key2 string) (string, bool) {
	if child, ok := parent[key1].(map[string]interface{}); ok {
		s, ok := child[key2].(string)
		return s, ok
	}
	return "", false
}

func parseTime(v interface{}) time.Time {
	if s, ok := v.(string); ok {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			return t.UTC()
		}
		if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func sortedMap(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteString("=")
		sb.WriteString(m[k])
		sb.WriteString(";")
	}
	return sb.String()
}

func sortedLabels(m map[string]string, excludes ...string) string {
	keys := make([]string, 0, len(m))
	excludeMap := make(map[string]bool)
	for _, e := range excludes {
		excludeMap[e] = true
	}

	for k := range m {
		if !excludeMap[k] {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteString("=")
		sb.WriteString(m[k])
		sb.WriteString(";")
	}
	return sb.String()
}
