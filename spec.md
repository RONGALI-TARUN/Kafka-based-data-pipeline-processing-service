# SPECIFICATION DOCUMENT (SPEC.md)

## Kafka-Based Data Generation and External Sorting Pipeline (Golang)

---

## 1. Objective

Build a **data pipeline in Golang** that:

1. Generates **50,000,000 CSV records**
2. Publishes them to Kafka topic: `source`
3. Consumes and sorts the data into three topics:

   * `id` (sorted by numeric id ascending)
   * `name` (sorted lexicographically ascending)
   * `continent` (sorted lexicographically ascending)

---

## 2. Constraints

| Resource | Limit                             |
| -------- | --------------------------------- |
| Memory   | ≤ 2GB                             |
| CPU      | ≤ 4 cores                         |
| Disk     | Local disk allowed for temp files |
| Runtime  | Optimize for fastest possible     |

---

## 3. Data Schema

Each record MUST follow:

```id="schema-format"
<id:int32>,<name:string>,<address:string>,<continent:string>
```

### Field Rules

* **id**

  * 32-bit signed integer
  * Range: [-2^31, 2^31-1]

* **name**

  * Only lowercase English letters `[a-z]`
  * Length: 10–15

* **address**

  * Characters: `[a-z0-9 ]`
  * Length: 15–20

* **continent**

  * EXACTLY one of:

    * North America
    * Asia
    * South America
    * Europe
    * Africa
    * Australia

---

## 4. System Components

### 4.1 Generator Service

#### Responsibilities:

* Generate valid records
* Publish to Kafka topic `source`

#### Requirements:

* Stream data (no buffering entire dataset)
* Use batching for Kafka writes

---

### 4.2 Sorter Service

#### Responsibilities:

* Consume from `source`
* Produce sorted outputs to:

  * `id`
  * `name`
  * `continent`

#### MUST:

* Handle data larger than memory
* Use external sorting

---

### 4.3 Kafka

#### Topics:

* `source`
* `id`
* `name`
* `continent`

---

## 5. Functional Requirements

---

### 5.1 Data Generation

#### Input:

* None

#### Output:

* 50M valid CSV records

#### Algorithm:

FOR i in 1..50M:

* Generate random id
* Generate name (length 10–15)
* Generate address (length 15–20)
* Pick continent
* Produce to Kafka

#### Constraints:

* Must not exceed memory limits
* Must use streaming writes

---

### 5.2 Sorting (Core Requirement)

#### IMPORTANT:

Sorting MUST NOT load all data into memory.

---

## 6. External Sorting Algorithm

---

### 6.1 Phase 1: Chunking

#### Parameters:

* `CHUNK_SIZE` ≈ 500,000 records (tunable)

#### Steps:

1. Read messages from Kafka
2. Accumulate until chunk full
3. Parse records
4. Sort chunk in memory
5. Write sorted chunk to disk
6. Repeat

#### Output:

* Multiple sorted chunk files

---

### 6.2 Phase 2: K-Way Merge

#### Steps:

1. Open all chunk files
2. Read first line from each file
3. Insert into min-heap
4. While heap not empty:

   * Extract smallest record
   * Write to Kafka output topic
   * Read next line from same file
   * Insert into heap

---

## 7. Sorting Comparators

---

### 7.1 Sort by ID

```id="id-sort"
compare(a, b):
    return a.id < b.id
```

---

### 7.2 Sort by Name

```id="name-sort"
compare(a, b):
    return a.name < b.name
```

---

### 7.3 Sort by Continent

```id="continent-sort"
compare(a, b):
    return a.continent < b.continent
```

---

## 8. File System Usage

* Temporary directory: `/tmp/chunks/`
* File naming:

  * `chunk_<sort_type>_<index>.csv`

#### MUST:

* Delete temp files after merge
* Use buffered I/O

---

## 9. Kafka Requirements

### Producer:

* Batch size ≥ 10,000
* Compression: Snappy or Gzip

### Consumer:

* Use consumer group
* Auto commit enabled or manual commit after processing

---

## 10. Concurrency Model

### Generator:

* 1–N goroutines for generation
* 1 Kafka writer (thread-safe or pooled)

### Sorter:

* Separate pipelines per sort type:

  * ID pipeline
  * Name pipeline
  * Continent pipeline

Each pipeline:

* Independent chunking
* Independent merge

---

## 11. Performance Requirements

* Must complete within reasonable time (< few hours)
* Must not exceed:

  * 2GB RAM
  * 4 CPU cores

---

## 12. Observability

### MUST log:

* Records generated
* Records processed
* Chunk files created
* Merge progress

### MUST measure:

* Total runtime
* Generation time
* Sorting time
* Merge time

---

## 13. Docker Requirements

---

### 13.1 Image MUST include:

* Golang runtime
* Kafka broker (or connect to external)
* All dependencies

---

### 13.2 Scripts

#### build.sh

* Builds Docker image

#### start.sh

* Starts Kafka
* Creates topics
* Runs generator
* Runs sorter

---

## 14. Execution Flow

1. Start container
2. Kafka starts
3. Topics created
4. Generator runs → fills `source`
5. Sorter runs:

   * Creates chunks
   * Merges chunks
   * Writes sorted outputs

---

## 15. Verification

### ID Topic

```id="verify-id"
IDs must be monotonically increasing
```

### Name Topic

```id="verify-name"
Names must be lexicographically sorted
```

### Continent Topic

```id="verify-continent"
Continents must be lexicographically sorted
```

---

## 16. Error Handling

* Kafka retries on failure
* File I/O retries
* Graceful shutdown on interrupt

---

## 17. Non-Functional Requirements

* Code must be modular
* Reusable components
* Idiomatic Go style
* Clear comments

---

## 18. Future Scalability (Optional)

* Add Kafka partitions
* Parallel sorting
* Distributed merge

---

## 19. Acceptance Criteria

✔ 50M records generated
✔ Data published to `source`
✔ Outputs correctly sorted in all 3 topics
✔ Memory usage ≤ 2GB
✔ Runs via Docker with single command

---

## 20. Deliverables

* Source code (Go)
* Dockerfile
* docker-compose.yml
* Shell scripts
* README.md
* This SPEC.md

---

END OF SPEC
