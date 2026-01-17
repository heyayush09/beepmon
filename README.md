# Beepmon

![Beepmon Logo](Beepmon-full.png)

**Beepmon** is an incident intelligence system focused on understanding *why* alerts fire, not just *that* they fired.

The goal is simple: during an incident, help answer whether alerts are caused by **internal system behavior** or by **upstream dependency degradation**, using evidence rather than assumptions.

---

## 🏗️ What Exists Today

Beepmon currently implements the **ingestion and normalization** layer.

This layer is responsible for receiving alerts from multiple providers, validating them, and storing them in a consistent internal format that later components can rely on.

*   🚫 There is no incident reasoning yet.
*   🚫 There is no correlation yet.
*   **This is intentional.**

---

## 📡 Supported Alert Sources (Current)

Beepmon ingests alerts via webhooks from:

*   🔴 **Prometheus Alertmanager**
*   🔶 **AWS CloudWatch** (via SNS → webhook)
*   🔷 **Google Cloud Monitoring**
*   ☁️ **Azure Monitor**

Each source has a dedicated parser that converts vendor-specific payloads into Beepmon’s internal model.

---

## 📐 Normalization

Incoming alerts are normalized into a canonical structure that captures:

*   🆔 **Alert Identity**
*   🚦 **State** (firing / resolved)
*   🔥 **Severity**
*   📦 **Affected Resource**
*   ⏰ **Timestamp**
*   🏷️ **Source**

Only fields required for later correlation are retained. Alerts that cannot be parsed or validated are **rejected**.

### 🔍 Alert Identity & Deduplication

Alerts are fingerprinted **deterministically** based on stable fields (name, resource, source, etc.).

This allows Beepmon to recognize the same alert across repeated webhook deliveries or minor payload variations, without relying on vendor-specific IDs.

### 🛡️ Persistence & Integrity

Each webhook request is treated as a single alert event.

*   If the alert payload is invalid or incomplete, it is **rejected** and not written to storage.
*   The system avoids partial or ambiguous state by design.

---

## 🪵 Logging

Beepmon uses structured logging with explicit error categories. Failures during ingestion are logged with enough context to understand:

*   **Which** source failed
*   **Why** it failed
*   **Which field** was missing or invalid

This is primarily for operating Beepmon itself.

---

## 🛠️ Development

### Requirements

*   **Go 1.22+**
*   **SQLite** (default) or PostgreSQL
*   **air** for hot reload (development)

### Running Locally (Development)

```bash
git clone https://github.com/heyayush09/beepmon.git
cd beepmon
cp .env.example .env
air
```

The server restarts automatically on code changes.

### Running Without Hot Reload

```bash
go build -ldflags "-X github.com/heyayush09/beepmon/internal/version.Version=0.1.0" \
  -o beepmon cmd/server/main.go

./beepmon
```

---

## 🔌 API Surface (Current)

*   ✅ **Webhook endpoint** for alert ingestion
*   💓 **Health check endpoint**

There is no UI and no outbound notification mechanism yet.

---

## 🚫 What Beepmon Is Not (Right Now)

*   ❌ It does not group alerts into incidents
*   ❌ It does not infer root cause
*   ❌ It does not correlate alerts with dependencies
*   ❌ It does not notify humans
*   ❌ It does not take remediation actions

All of this comes later, once the data layer is solid.

---

## 🔮 What Comes Next

### 🧩 Alert Causality Engine (ACE)

The next major component will group alerts into incident candidates and order them temporally. The intent is to identify:

*   Which alert appeared **first**
*   Which alerts are likely **downstream effects**
*   How long the incident lasted

This will work even with partial alert coverage.

### 🌐 External Dependency Availability Authority (EDAA)

EDAA will maintain independent availability timelines for external dependencies such as:

*   ☁️ Cloud provider control-plane APIs
*   💳 Payment providers
*   🔐 Authentication services

Availability data will be collected via minimal, read-only probes. This data becomes **evidence** for later classification.

### 🧠 Incident Similarity & Memory

Beepmon will store incident signatures (alerts involved, dependency state, duration). Similarity search allows answering:

> *"Have we seen something like this before?"*
> *"How did it usually resolve?"*
> *"Did it require internal action last time?"*

Similarity results are not useful on their own — they will be surfaced through a reporting layer.

### 📊 Reporting & Surfaces (Planned)

Similarity and incident explanations will eventually be exposed through one or more of:

*   🖥️ A read-only UI
*   💬 Notifications (Slack, email, etc.)
*   🔌 APIs for downstream systems

The exact surface is intentionally not fixed yet. The system is designed so that intelligence is computed independently of how it is delivered.

### 📈 Metrics (Planned)

Operational metrics may be exposed for ingestion rates, validation failures, alert volume by source, and dependency availability timelines.

---

## 👷 Contributing

This project is under active development. Feedback, PRs, and ideas welcome!

## 📄 License

MIT © Ayush Mani
