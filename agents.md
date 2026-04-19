# AGENT.md

## Implementation Guide for Kafka-Based Data Pipeline (Golang)

---

## 1. Purpose

This document provides **step-by-step instructions** for an AI agent or engineer to implement the system defined in `SPEC.md`.

The goal is to ensure:

* Correctness
* Performance under constraints
* Clean, modular, idiomatic Go code

---

## 2. High-Level Tasks

The implementation MUST be completed in this order:

1. Project setup
2. Data model definition
3. Kafka abstraction layer
4. Generator implementation
5. External sorting implementation
6. Multi-pipeline sorter
7. Dockerization
8. Automation scripts
9. Metrics and logging
10. Verification tooling

DO NOT skip steps.

---

## 3. Project Setup

### 3.1 Initialize Go Module

```bash
go mod init kafka-pipeline
```

---

### 3.2 Required Dependencies

* Kafka client:

  * `github.com/segmentio/kafka-go`

DO NOT use heavy frameworks.

---

### 3.3 Directory Structure

Create the following structure:

```id="agent-structure"
cmd/
  generator/
  sorter/

internal/
  model/
  kafka/
  generator/
  sorter/

scripts/

tmp/   (for chunk files)
```

---

## 4. Data Model

Create:

`internal/model/record.go`

### Requirements:

* Define struct:

  * `ID int32`
  * `Name string`
  * `Address string`
  * `Continent string`

* Provide:

  * `ToCSV() string`
  * `ParseCSV(string) Record`

Parsing MUST avoid unnecessary allocations.

---

## 5. Kafka Layer

Create reusable Kafka utilities:

`internal/kafka/`

### Implement:

#### Producer

* Configurable topic
* Batch writes
* Compression enabled

#### Consumer

* Configurable topic + group
* Stream messages continuously

#### Requirements:

* Reusable across generator and sorter
* No business logic inside Kafka layer

---

## 6. Generator Implementation

Location:

```
cmd/generator/main.go
internal/generator/
```

---

### Requirements:

* Generate EXACTLY 50M records
* Stream directly to Kafka (`source`)
* DO NOT buffer entire dataset

---

### Implementation Steps:

1. Create random generators:

   * name (a-z, length 10–15)
   * address (a-z0-9 + space, length 15–20)
   * continent (fixed list)

2. Loop until 50M records:

   * Construct record
   * Convert to CSV
   * Send to Kafka

---

### Performance Rules:

* Use batching (≥ 10K messages)
* Avoid string concatenation inefficiencies
* Use goroutines if needed but limit CPU usage

---

## 7. External Sorting (CRITICAL)

Location:

```
internal/sorter/
```

---

## 7.1 General Rules

* MUST NOT load all data into memory
* MUST use chunk-based sorting
* MUST use k-way merge

---

## 7.2 Chunking Phase

### Implement:

`chunk_sort.go`

#### Steps:

1. Read from Kafka
2. Accumulate up to `CHUNK_SIZE`
3. Parse records
4. Sort using comparator
5. Write sorted chunk to disk

---

### File Rules:

* Directory: `/tmp/chunks/`
* Naming:

  ```
  chunk_<type>_<index>.csv
  ```

---

### Memory Constraint:

* CHUNK_SIZE must be tuned (~500K)
* Ensure total memory < 2GB

---

## 7.3 Sorting Functions

Implement 3 comparators:

* By ID
* By Name
* By Continent

Use `sort.Slice`

---

## 7.4 Merge Phase

Implement:

`merge.go`

---

### Algorithm:

1. Open all chunk files
2. Read first record from each
3. Insert into min-heap
4. Repeat:

   * Extract smallest
   * Write to Kafka
   * Read next from same file
   * Insert into heap

---

### Requirements:

* Use efficient heap implementation
* Use buffered readers
* Close files properly

---

## 8. Multi-Pipeline Sorter

Location:

```
cmd/sorter/main.go
```

---

### MUST:

Run 3 independent pipelines:

* ID pipeline
* Name pipeline
* Continent pipeline

---

### Execution Strategy:

EITHER:

* Sequential (safe, lower memory)

OR:

* Parallel (ONLY if memory allows)

---

## 9. Dockerization

---

### Dockerfile MUST:

* Install Go
* Install Kafka (or use lightweight image)
* Build binaries:

  * generator
  * sorter

---

## 10. Scripts

---

### build.sh

* Build Docker image

---

### start.sh

MUST:

1. Start Kafka
2. Create topics:

   * source
   * id
   * name
   * continent
3. Run generator
4. Run sorter

---

## 11. Logging & Metrics

---

### MUST LOG:

* Records generated
* Records consumed
* Chunk files created
* Merge progress

---

### MUST MEASURE:

* Total runtime
* Generation time
* Sorting time
* Merge time

---

## 12. Error Handling

---

### MUST HANDLE:

* Kafka failures (retry)
* File I/O errors
* Partial writes
* Graceful shutdown

---

## 13. Verification

---

### Provide tools/scripts to verify:

#### ID sorting:

* Monotonically increasing

#### Name sorting:

* Lexicographically sorted

#### Continent sorting:

* Lexicographically sorted

---

## 14. Performance Guidelines

---

### DO:

* Use buffered I/O
* Use batch Kafka writes
* Reuse memory where possible

---

### DO NOT:

* Load entire dataset into memory
* Use unnecessary JSON encoding
* Spawn unbounded goroutines

---

## 15. Code Quality Rules

---

* Use idiomatic Go
* Keep functions small and reusable
* Add comments for non-obvious logic
* Avoid global state
* Separate concerns clearly

---

## 16. Completion Checklist

---

Agent MUST verify:

* [ ] 50M records generated
* [ ] Data written to Kafka `source`
* [ ] All 3 outputs sorted correctly
* [ ] Memory usage ≤ 2GB
* [ ] Runs via Docker
* [ ] Scripts fully automated

---

## 17. Final Notes

* Prioritize correctness first, then performance
* External sorting is the most critical part
* Keep implementation simple and predictable
* Avoid over-engineering

---

END OF AGENT.md
