# TASKS.md

## Granular Execution Plan for Kafka-Based Data Pipeline (Golang)

---

## 0. Execution Rules

* Follow tasks **strictly in order**
* Do NOT skip validation steps
* Each task must compile/run before moving forward
* Keep memory usage in mind at all times
* Commit or checkpoint after each major section

---

## 1. Project Initialization

### 1.1 Create Project

```bash
mkdir kafka-pipeline && cd kafka-pipeline
go mod init kafka-pipeline
```

---

### 1.2 Create Directory Structure

```bash
mkdir -p cmd/generator
mkdir -p cmd/sorter
mkdir -p internal/{model,kafka,generator,sorter}
mkdir -p scripts tmp/chunks
```

---

### 1.3 Install Dependencies

```bash
go get github.com/segmentio/kafka-go
```

---

### ✅ Validation

* `go mod tidy` runs without errors
* Project builds (empty main files)

---

## 2. Data Model

### 2.1 Create Record Struct

File: `internal/model/record.go`

Implement:

* Struct definition
* `ToCSV()`
* `ParseCSV(string)`

---

### 2.2 Add Utility Parsers

* Fast split (avoid heavy parsing)
* Extract:

  * ID
  * Name
  * Continent

---

### ✅ Validation

* Unit test:

  * Serialize → Deserialize → Compare equality

---

## 3. Kafka Layer

### 3.1 Implement Producer

File: `internal/kafka/producer.go`

Features:

* Configurable topic
* Batch writes (≥10K)
* Compression enabled

---

### 3.2 Implement Consumer

File: `internal/kafka/consumer.go`

Features:

* Continuous streaming
* Group support

---

### 3.3 Add Config Struct

* Brokers
* Topics
* Batch sizes

---

### ✅ Validation

* Write test:

  * Produce → Consume → Verify message

---

## 4. Generator Service

### 4.1 Random Data Functions

File: `internal/generator/random.go`

Implement:

* `RandomName()`
* `RandomAddress()`
* `RandomContinent()`

---

### 4.2 Generator Logic

File: `internal/generator/generator.go`

Steps:

* Loop until 50M records
* Generate record
* Convert to CSV
* Send to Kafka

---

### 4.3 CLI Entrypoint

File: `cmd/generator/main.go`

* Initialize Kafka producer
* Call generator

---

### ✅ Validation

* Run generator for 1K records
* Verify Kafka topic `source` populated

---

## 5. Sorting Infrastructure

---

## 5.1 Define Config

File: `internal/sorter/config.go`

* CHUNK_SIZE (default 500K)
* TMP_DIR (`/tmp/chunks`)

---

## 5.2 Implement Comparators

File: `internal/sorter/comparator.go`

Functions:

* CompareByID
* CompareByName
* CompareByContinent

---

### ✅ Validation

* Unit tests for sorting correctness

---

## 6. Chunking Phase

---

### 6.1 Implement Chunk Reader

File: `internal/sorter/chunk_reader.go`

* Read from Kafka
* Buffer up to CHUNK_SIZE

---

### 6.2 Implement Chunk Sort

File: `internal/sorter/chunk_sort.go`

Steps:

1. Receive chunk
2. Sort using comparator
3. Write to file

---

### 6.3 File Writer

* Buffered writes
* One line per record

---

### 6.4 Track Chunk Files

* Maintain list of file paths

---

### ✅ Validation

* Run with small dataset (10K)
* Ensure chunk files are:

  * Created
  * Sorted internally

---

## 7. Merge Phase

---

### 7.1 Implement Heap Structure

File: `internal/sorter/heap.go`

* Min-heap based on comparator

---

### 7.2 Implement Merge Logic

File: `internal/sorter/merge.go`

Steps:

1. Open all chunk files
2. Read first line from each
3. Push into heap
4. Loop:

   * Pop smallest
   * Write to Kafka
   * Read next line
   * Push back

---

### 7.3 Kafka Writer Integration

* Stream merged output to correct topic

---

### ✅ Validation

* Merge 2–3 chunk files manually
* Verify final order is correct

---

## 8. Sort Pipeline

---

### 8.1 Create Pipeline Function

File: `internal/sorter/pipeline.go`

Function:

```go
RunPipeline(sortType string, topicOut string)
```

Steps:

1. Chunking
2. Merge
3. Cleanup temp files

---

### 8.2 Implement Cleanup

* Delete chunk files after merge

---

### ✅ Validation

* Run single pipeline (ID)
* Verify Kafka output sorted

---

## 9. Multi-Pipeline Orchestration

---

### 9.1 Sorter Entrypoint

File: `cmd/sorter/main.go`

---

### 9.2 Execution Strategy

Start pipelines:

Option A (safe):

* Sequential execution

Option B (advanced):

* Parallel with controlled concurrency

---

### ✅ Validation

* All 3 topics populated
* Each correctly sorted

---

## 10. Metrics & Logging

---

### 10.1 Add Timers

Measure:

* Generation time
* Chunking time
* Merge time
* Total runtime

---

### 10.2 Add Logs

Log:

* Progress every N records
* Chunk creation
* Merge progress

---

### ✅ Validation

* Logs are readable and useful

---

## 11. Dockerization

---

### 11.1 Create Dockerfile

* Install Go
* Build binaries
* Install Kafka

---

### 11.2 Create docker-compose.yml

* Kafka service

---

### ✅ Validation

* `docker build` succeeds

---

## 12. Automation Scripts

---

### 12.1 build.sh

```bash
docker build -t kafka-pipeline .
```

---

### 12.2 start.sh

Steps:

1. Start Kafka
2. Create topics
3. Run generator
4. Run sorter

---

### ✅ Validation

* Single command runs full pipeline

---

## 13. End-to-End Test

---

### 13.1 Small Dataset Test

* Generate 10K records
* Run full pipeline

---

### 13.2 Validate Sorting

Check:

* ID ascending
* Name sorted
* Continent sorted

---

## 14. Scale Test

---

### 14.1 Increase to 1M

* Monitor memory usage

---

### 14.2 Final Run

* Execute full 50M pipeline

---

## 15. Performance Tuning

---

### Adjust:

* CHUNK_SIZE
* Kafka batch size
* Goroutines count

---

### Measure impact:

* Runtime
* Memory usage

---

## 16. Final Validation Checklist

---

* [ ] 50M records generated
* [ ] Source topic populated
* [ ] ID topic sorted correctly
* [ ] Name topic sorted correctly
* [ ] Continent topic sorted correctly
* [ ] Memory ≤ 2GB
* [ ] Runs via Docker
* [ ] Logs + metrics present

---

## 17. Cleanup

---

* Remove temp files
* Ensure graceful shutdown
* Verify no resource leaks

---

END OF TASKS.md
