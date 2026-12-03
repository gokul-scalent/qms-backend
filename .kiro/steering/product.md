---
inclusion: always
---

# Product Steering: Raychem RPG Integrated Digital QMS

## 1. Overview

An integrated, workflow-driven Quality Management System (QMS) for Raychem RPG (P) Limited. It digitizes, centralizes and standardizes quality processes across business units, plants, departments, products, processes and suppliers.

- Every module is a business workflow with defined stages, responsibilities, validations, approvals, notifications, audit history and closure conditions. It is not a set of independent data-entry forms.
- Objectives: replace manual processes, standardize workflows, give central visibility, enforce role-based approvals, keep full traceability and evidence, track pending and overdue actions, provide dashboards and reports, and integrate with enterprise applications where technically feasible.

## 2. Modules

Seven modules form one product. Each has its own workflows, records, permissions, validations, dashboards and lifecycle, and reuses the common platform capabilities (section 10).

| # | Module | Code |
|---|---|---|
| 1 | Change Management System | CMS |
| 2 | Customer Specific Requirement Management | CSR |
| 3 | Deviation / Non-Conformance Management | NC |
| 4 | Document Management System | DMS |
| 5 | Gauge Management System | GMS |
| 6 | Cost of Poor Quality Management | COPQ |
| 7 | Supplier Quality Management System | SQMS |

Note: the backend currently implements only the `core` service (users, roles, home). The module descriptions below are product direction, not an implemented or approved design. Do not infer schema, routes or roles from them without confirmation.

---

## 3. CMS: Change Management

**Purpose:** governed workflow to initiate, evaluate, approve, implement and close changes across plants, products and processes.

**Change categories (8):** Man, Machine, Method, Material / Raw Material, Design, Measurement System, Management Policy, Supplier.

**Capabilities:** initiate proposal; capture category, reason, plant, product, process and proposed implementation date; attach evidence; feasibility assessment; identify Cross Functional Team (CFT); Quality/Customer/Safety risk assessment; mitigation and implementation action plans; customer intimation/approval and evidence; old inventory and material disposition; small-lot, pilot and PPAP validation where applicable; implementation and effectiveness verification; generate and release the change document; revision history, effective dates and approval records.

**Workflow:**
1. Change Proposal Initiation
2. Change Classification
3. Feasibility Assessment
4. CFT Identification
5. Risk Assessment
6. Risk Mitigation Planning
7. Customer Intimation / Approval (where required)
8. Change Implementation Planning
9. Inventory Management
10. Change Validation / PPAP (where applicable)
11. Implementation Review
12. Change Document Release
13. Closure

The workflow supports rework, rejection, approval and conditional progression.

**Rules:**
- No progression without mandatory information.
- Feasibility is assessed before implementation planning.
- High-risk changes require documented mitigation actions.
- Customer approval is obtained wherever required.
- Implementation follows approved action plans and cutoff dates.
- Validation completes before final release where applicable.
- Every approval, rejection, revision and implementation action is traceable.

**Integration:** assess feasibility of integrating with the existing ECN / Engineering Change application and QMS/portal master data. Do not assume this system replaces the ECN application.

---

## 4. CSR: Customer Specific Requirements

**Purpose:** portal-based process to capture, review, approve, deploy and monitor OEM customer-specific requirements.

**Capabilities:** customer-wise and business-unit-wise CSR repository; capture new requirements; technical and cross-functional review; approval and controlled release; revision history, effective dates and superseded requirements; acknowledgement and communication records; trigger reviews of affected systems and controls; compliance evidence; dispatch-release verification; searchable reports and dashboards.

**Workflow:**
1. Customer Requirement Identification
2. Requirement Registration
3. Requirement Classification
4. Cross-Functional Review
5. Impact Assessment
6. Approval
7. Controlled Release
8. Communication to Stakeholders
9. Implementation and Compliance Monitoring
10. Dispatch-Release Verification
11. Periodic Review and Revision

**Rules:**
- Each requirement is tied to an OEM customer and business unit.
- Only authorized users create, review, approve or release requirements.
- Superseded revisions stay available for traceability.
- A requirement change triggers impact reviews.
- Compliance evidence is maintained.
- Dispatch-release verification uses applicable approved requirements.

**Integration:** customer, business unit and master data systems, where feasible. The final CSR workflow and validation rules are an open decision.

---

## 5. NC: Deviation / Non-Conformance

**Purpose:** centralized, standardized management of deviations and non-conformances for products, processes, raw materials, suppliers and services across plants and relevant suppliers.

**Categories:** Design, Supplier, Raw Material, Process.

**Capabilities:** create deviation/NC requests; generate unique deviation numbers; capture affected products, processes, lots and materials; reasons and evidence; place lots/materials on hold; red-tag / containment information; technical feasibility and attribution review; routing to technical stakeholders and their comments; Safety/Quality/Delivery risk assessment; mitigation plans; Root Cause Analysis (RCA); CAPA planning, responsibilities, target dates, implementation evidence and effectiveness verification; approval and closure.

**Workflow:**
1. Deviation Initiation
2. Deviation Classification
3. Lot / Material Containment
4. QA Review
5. Technical Stakeholder Assignment
6. Deviation Number Generation
7. Attribution and Feasibility Assessment
8. Stakeholder Review
9. Risk Assessment
10. Mitigation Planning
11. Root Cause Analysis
12. CAPA Planning
13. Plant Quality Head Approval
14. CAPA Implementation
15. Effectiveness Verification
16. Final Closure

**Responsibility mapping:** Design = Engineering + QA; Supplier = Supplier Quality Assurance (SQA); Raw Material = Material Engineering + QA; Process = Process Engineering + QA. Other responsibilities follow approved roles and workflow configuration.

**Rules:**
- Affected lots are on hold and identified until appropriate approval.
- Risk assessment is mandatory; high-risk deviations require mitigation planning.
- Supplier-related deviations follow the applicable SCAR process.
- CAPA implementation target: critical deviations under 10 days; non-critical under 15 days.
- Ineffective CAPA is returned for further corrective action.
- Final closure requires verification and authorized approval.
- Full traceability is maintained.

**Reports:** deviation ageing, pending approvals, approval cycle time, repeat deviations, CAPA ageing, overdue actions, plant-wise trends.

---

## 6. DMS: Document Management

**Purpose:** central repository and controlled lifecycle for quality documents. Users must always access the latest approved version.

**Document levels:** L1 Apex Manual; L2 Process Flow Diagrams and business-level SOPs; L3 Work Instructions; L4 Forms and Formats.

**Capabilities:** repository; creation, registration, classification and categorization; revision and updation; review and approval including Department Head approval; controlled release; revision history; effective dates; superseded document management; search and retrieval; ownership; ageing and revision monitoring; approval notifications and escalations.

**Workflow:**
1. Document Initiation
2. Document Classification
3. Document Preparation
4. Review
5. Rework (where required)
6. Department Head Approval
7. Document Release
8. Controlled Distribution
9. Revision / Amendment
10. Supersession and Archival

**Rules:**
- Every controlled document has a unique identification.
- Only authorized users initiate or revise controlled documents.
- Documents go through the applicable review and approval.
- Users get the latest approved version; superseded versions remain available for traceability.
- Unapproved documents are never presented as approved controlled documents.

**Baseline:** about 1,260 documents across four levels, for migration assessment. The revision and archival policy is an open decision.

---

## 7. GMS: Gauge Management

**Purpose:** lifecycle management of Inspection, Measuring Tools and Equipment (IMTE) across plants.

**Capabilities:** plant-wise IMTE master; unique gauge ID; category, specification, range, least count; location, ownership, manufacturer; requirement and approval; procurement and receipt; identification and commissioning; internal/external calibration scheduling and frequencies; advance reminders; overdue and out-of-calibration status; damaged, lost and under-maintenance status; certificates and history cards; calibration results and acceptance criteria; breakdown, repair and preventive maintenance; movement tracking; temporary issue and return; out-of-calibration impact assessment and affected-product review; retirement, scrap and disposal.

**Workflow:**
1. Gauge Requirement
2. Requirement Approval
3. Procurement
4. Receipt and Identification
5. Commissioning
6. Calibration Planning
7. Calibration Execution
8. Calibration Result Review
9. Calibration Approval / Release
10. Periodic Monitoring
11. Breakdown / Repair / Maintenance
12. Out-of-Calibration Impact Assessment
13. Retirement / Scrap / Disposal

**Rules:**
- Every gauge has a unique identification.
- Calibration schedules follow defined frequencies, with advance alerts before due dates.
- Overdue or out-of-calibration gauges are blocked or flagged to prevent unintended use.
- Certificates and history are maintained.
- Affected products are assessed on an out-of-calibration finding.
- Retirement and disposal follow authorized approval workflows.

**Reports:** calibration compliance, due/overdue gauges, plant-wise status, maintenance history, calibration turnaround time, maintenance costs.

**Baseline:** about 4,698 gauges. Acceptance criteria and escalation timelines are open decisions.

---

## 8. COPQ: Cost of Poor Quality

**Purpose:** organization-wide platform to capture, calculate, approve, consolidate and analyze COPQ with standardized definitions and formulas.

**Capabilities:** create COPQ instances; capture NC/issue details, PCN, quantity, plant, business unit, line, machine/station; Internal and External categories with dynamic subcategories; cost elements per category; fetch costs from external systems; authorized manual entry; input validation; calculation by approved formulas; review and correction; approval; monthly and business-unit consolidation; warranty provisions and sales information; month-end freeze; dashboards.

**Categories (examples; final master to be confirmed):**
- Internal: in-house rejection; supplier rejection at line; supplier rejection at incoming inspection.
- External: customer complaint (goodwill); customer complaint (warranty).

**Inputs:**
- Potential external: man-hour rate, NCV cost, testing PO cost, per-piece cost, consumable cost, customer complaint expenses, logistics cost, supplier debit note value, third-party service invoice value, storage invoice value, machine hourly rate, accommodation and travel.
- Manual: man-hours, manpower count, consumable quantity, rejected quantity, customer penalties, revenue loss.

**Workflow:**
1. Create COPQ Instance
2. Capture Non-Conformance Details
3. Select Category
4. Select Subcategory
5. Identify Applicable Cost Elements
6. Fetch Available External Data
7. Review Fetched Information
8. Enter Missing Manual Values
9. Validate Required Inputs
10. Calculate COPQ
11. PQ Head Approval
12. Monthly and Business-Unit Consolidation
13. Plant Finance Coordinator Approval
14. Warranty Provision and Sales Entry
15. Plant Head Approval
16. Month-End Freeze
17. Dashboard Reporting

**Rules:**
- Use approved formulas per cost element and category-specific input requirements.
- Missing external data is identified and handled through controlled manual input where permitted.
- Later-month costs are added as additional parts of the original instance, reflected in the month they occurred, with original traceability preserved.
- Approved month-end values are frozen. Post-freeze correction needs an explicitly approved adjustment process.

**Integration:** assess Oracle, manual data sheets, CCM Portal and CMMS.

**Blocking dependency:** do not build the calculation engine until the approved element list (15+ elements, nearly double that in cost inputs), formulas, allocation rules and source mappings are confirmed.

---

## 9. SQMS: Supplier Quality Management

**Purpose:** digitize the supplier quality lifecycle across business units, plants and approved suppliers.

**Capability areas:**
- **A. Supplier master:** central master; business unit and plant associations; commodity and material/service classification; category, criticality, risk; approval status.
- **B. Assessment:** configurable questionnaires; responses; scoring; evidence and assessor comments; risk evaluation; approval criteria; reassessment scheduling.
- **C. Onboarding:** requests; mandatory document checklists; document validation and expiry monitoring; approval routing; activation control.
- **D. Product development:** feasibility; technical review; APQP; samples; inspection results; PPAP/FAI approvals; supplier deviations; closure.
- **E. Surveillance:** audit and visit planning; process/product checks; findings; SCAR/CAPA; responsibilities and target dates; evidence; effectiveness verification; closure.
- **F. Performance:** periodic scorecards (quality, delivery, responsiveness); complaints, deviations and SCAR closure monitoring; thresholds and ratings; development plans and escalations.
- **G. Lifecycle decisions:** upgradation, development plans, probation, blocking, requalification, exit.
- **H. Exit:** reasons; risk/impact assessment; clear open actions; material and tooling disposition; stakeholder approvals; final closure.
- **I. Communication:** meeting records, MOM and action items; acknowledgements; reminders; escalation history.

**Reports:** supplier risk, onboarding status, development ageing, surveillance calendar, audit findings, overdue SCAR/CAPA, performance trends, upgradation, exit status.

**Integration:** assess ERP, QMS and master data applications.

**Baseline:** 671+ suppliers across 18 commodities. Scorecard thresholds, ratings, and supplier portal access and licensing are open decisions.

---

## 10. Common Platform Capabilities

Use these consistently across modules.

- **Access management:** role-based access; module-, plant-, business-unit-, department- and function-level restrictions; supplier-specific access where required; approval permissions; controlled visibility of confidential data.
- **Workflow:** configurable stages; role-based task assignment; multi-level approvals; conditional transitions; approve, reject and send-back; rework; action ownership; due dates; escalation; workflow history.
- **Notifications:** pending actions, approvals, due-date reminders, overdue, expiry, escalation and completion alerts, generated per module-specific rules.
- **Audit and traceability:** record history for creation, modification, status transitions, approval/rejection, rework, evidence uploads, revisions, key decisions and closure. Never silently overwrite history.
- **Attachments and evidence:** supporting documents, certificates, inspection records, audit findings, photographs, implementation, approval, customer communication and corrective action evidence.
- **Dashboards and reports:** pending and overdue activities, workflow ageing, approval status, process performance, compliance, plant- and business-unit-wise performance, trends. Visibility follows user authorization and data access rules.

## 11. Organization Context

Support: Corporate, Business Units, Plants, Departments, Functions, Employees, authorized external Suppliers, Customers/OEMs. Associate records and workflows with the relevant entities. Allow cross-plant visibility only where authorized. Organizational master data and ownership are validated in discovery.

## 12. Integration Principles

| Module | External system |
|---|---|
| CMS | Existing ECN / Engineering Change application |
| CSR | Master data; existing QMS/portal |
| NC | QMS, supplier and master data |
| DMS | None specified |
| GMS | None specified |
| COPQ | Oracle, manual data sheets, CCM Portal, CMMS inputs |
| SQMS | ERP, QMS, master data |

- Design integrations only after validating source systems, data ownership, interfaces, synchronization needs and responsibilities.
- Never assume an integration is available or approved.
- Never assume the QMS replaces an existing enterprise application.

## 13. Data Migration Baselines

| Area | Baseline |
|---|---|
| Documents | ~1,260 |
| Gauges | ~4,698 |
| Suppliers | 671+ across 18 commodities |
| NC | Historical volumes and cycle times |
| COPQ | 15+ elements, ~2x as many cost inputs |

Migration scope, source quality, historical period, attachment migration, reconciliation and archival policy are confirmed in discovery.

## 14. Acceptance Principles

Each module is accepted against an approved requirements traceability matrix. Testing covers: end-to-end workflows, role-based access, approval/rejection, rework and exceptions, notifications and escalations, dashboard and report accuracy, evidence, revision history, audit trail, integrations, and migration reconciliation.

A feature proposed during implementation is not an approved requirement. Scope changes go through the agreed business change-control process.

## 15. Rules for AI-Assisted Development

For any new or changed functionality:

1. Identify the relevant QMS module and its business objective, and follow its documented workflow.
2. Identify responsible roles and approval responsibilities.
3. Implement the documented validations and business rules.
4. Preserve traceability (audit history, evidence, revisions).
5. Consider plant, business-unit and role-based visibility.
6. Consider notifications, escalations, ageing, dashboards and reporting.
7. Consider integration dependencies.
8. Do not break existing module workflows. Keep backward compatibility with approved processes.
9. Do not invent business rules, approval hierarchies, timelines, formulas, thresholds or master values. Do not treat proposals or technical assumptions as approved scope.
10. When a requirement is missing or ambiguous, or depends on an open decision (section 16), stop and ask. Record the unresolved item in the plan or report.

Engineering rules (layering, API, database, testing) live in the other steering files. This file defines business intent only.

## 16. Open Decisions (do not invent values)

Treat as unconfirmed until the business confirms:

- Organizational hierarchy and master-data ownership
- Role and permission matrix
- Approval hierarchy per workflow
- Detailed workflow transitions and exception scenarios
- Final CSR workflow and validation rules
- DMS revision and archival policy
- Gauge calibration acceptance criteria and escalation timelines
- COPQ elements, formulas and source mappings
- Supplier scorecard thresholds and ratings
- Supplier portal access and licensing
- Integration methods and sources of truth
- Migration cut-off dates and historical scope
- Hosting, deployment, security and availability requirements
- Notification channels and escalation schedules
- Electronic approval and acknowledgement requirements

## 17. Vision

A centralized, traceable, workflow-driven quality environment where employees, departments, plant management, quality teams, suppliers and other authorized stakeholders work through controlled digital processes. Each module covers the full lifecycle from initiation through review, approval, execution, monitoring and closure, to improve governance, compliance, accountability and transparency.
