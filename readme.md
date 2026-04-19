# Kafka Data Pipeline

This project implements a data generation and external sorting pipeline using Golang and Kafka.

## Prerequisites

- Docker
- Docker Compose

## Build

Run the build script:

```bash
./build.sh
```

## Run

Run with Docker Compose:

```bash
docker-compose up
```

This will start the pipeline, generate 50 million records, sort them, and output to Kafka topics.

## Topics

- `source`: Input data
- `id`: Sorted by ID
- `name`: Sorted by name
- `continent`: Sorted by continent

## Architecture

- Generator: Produces random CSV records
- Sorter: Uses external merge sort to sort data without exceeding memory limits

## Constraints

- Memory: ≤ 2GB
- CPU: ≤ 4 cores

---

## 5. Sorting Strategy

Three independent sorting pipelines are executed:

| Topic     | Sorting Rule              |
| --------- | ------------------------- |
| id        | Numeric ascending         |
| name      | Lexicographical ascending |
| continent | Lexicographical ascending |

Each pipeline:

* Reuses the same chunking + merge logic
* Applies a different comparator

---

## 6. Performance Considerations

### 6.1 Memory Management

* Fixed chunk size ensures bounded memory usage
* No full dataset buffering

### 6.2 Disk I/O

* Sequential reads/writes for efficiency
* Buffered I/O used throughout

### 6.3 Kafka Optimization

* Batch writes
* Message compression enabled
* Minimal serialization overhead (raw CSV)

### 6.4 Concurrency

* Goroutines used for:

  * Data generation
  * Kafka production/consption
* Worker pools limit CPU usage

---

## 7. Resource Constraints Compliance

| Resource | Strategy                     |
| -------- | ---------------------------- |
| Memory   | External sorting, chunking   |
| CPU      | Controlled goroutines        |
| Disk     | Temporary chunk files        |
| Network  | Kafka batching + compression |

---

## 8. Runtime Metrics

The system records:

* Total execution time (wall clock)
* Generation time
* Sorting time
* Merge time

---

## 9. Deployment

### Containerization

The entire system is packaged using **Docker**, including:

* Golang runtime
* Kafka broker
* All dependencies

### Automation

Shell scripts are provided for:

* Build (`build.sh`)
* Start (`start.sh`)
* Topic creation
* Pipeline execution

---

## 10. Verification

### Data Validation

To verify correctness:

#### ID Sorting

```
awk -F',' '{print $1}' | sort -n -c
```

#### Name Sorting

```
awk -F',' '{print $2}' | sort -c
```

#### Continent Sorting

```
awk -F',' '{print $4}' | sort -c
```

---

## 11. Bottleneck Analysis

### Primary Bottlenecks

1. **Disk I/O**

   * Chunk write/read operations

2. **Merge Phase**

   * Heap operations across multiple files

3. **Kafka Throughput**

   * Network and broker limits

---

## 12. Scalability Considerations

With additional resources:

* Use Kafka partitions for parallelism
* Run multiple sorter instances
* Distribute sorting workload
* Transition to distributed systems (e.g., Spark-like architecture)

---

## 13. Future Improvements

* Use radix sort for numeric fields
* Implement memory-mapped file access
* Optimize merge phase with fewer passes
* Add metrics/observability (Prometheus)

---

## 14. Conclusion

This pipeline demonstrates:

* Efficient large-scale data processing under constraints
* Use of external sorting for scalability
* Clean, modular Go implementation
* Production-ready architecture with Kafka and Docker

The system is designed to be both **correct and performant**, while remaining simple to deploy and verify.
