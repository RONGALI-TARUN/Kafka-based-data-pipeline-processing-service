You are a senior distributed systems engineer.

Your task is to write a highly detailed, implementation-ready SPEC.md document for a data pipeline project in Golang.

The SPEC should be written so that another engineer or AI agent can directly implement the system without needing clarification.

------------------------
PROJECT DESCRIPTION
------------------------

Build a Kafka-based data pipeline with the following requirements:

1. Generate 50 million CSV records with this schema:

   id (int32)
   name (string, lowercase a-z, length 10–15)
   address (string, a-z0-9 + spaces, length 15–20)
   continent (one of: North America, Asia, South America, Europe, Africa, Australia)

2. Publish generated data to Kafka topic: "source"

3. Consume from "source" and produce 3 sorted outputs:
   - Sort by id (numeric ascending) → topic "id"
   - Sort by name (lexicographic ascending) → topic "name"
   - Sort by continent (lexicographic ascending) → topic "continent"

------------------------
CONSTRAINTS
------------------------

- Memory limit: 2GB
- CPU limit: 4 cores
- Data size: too large to fit in memory
- Must use external sorting (chunk + merge)
- Must be optimized for performance

------------------------
REQUIREMENTS FOR THE SPEC
------------------------

The SPEC.md must include:

1. Clear system architecture
2. Precise data schema definition
3. Step-by-step algorithms:
   - Data generation
   - Chunk-based sorting
   - K-way merge
4. Exact comparator definitions for sorting
5. File system usage for chunk storage
6. Kafka producer/consumer requirements
7. Concurrency model (goroutines, workers)
8. Performance considerations and optimizations
9. Bottleneck analysis
10. Runtime measurement requirements
11. Docker and execution requirements
12. Verification steps to validate correctness
13. Error handling expectations
14. Acceptance criteria

------------------------
STYLE REQUIREMENTS
------------------------

- Write in clean Markdown (SPEC.md format)
- Be precise, structured, and unambiguous
- Avoid vague language
- Use bullet points, tables, and pseudocode where helpful
- Make it implementation-ready (agent-friendly)
- Do NOT include unnecessary explanations or storytelling
- Focus on clarity and completeness

------------------------

Output only the SPEC.md content.