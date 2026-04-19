#!/bin/bash

# Start Zookeeper
/kafka/bin/zookeeper-server-start.sh -daemon /kafka/config/zookeeper.properties

sleep 10

# Start Kafka
/kafka/bin/kafka-server-start.sh -daemon /kafka/config/server.properties

sleep 10

# Create topics
/kafka/bin/kafka-topics.sh --create --topic source --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1 --if-not-exists
/kafka/bin/kafka-topics.sh --create --topic id --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1 --if-not-exists
/kafka/bin/kafka-topics.sh --create --topic name --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1 --if-not-exists
/kafka/bin/kafka-topics.sh --create --topic continent --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1 --if-not-exists

sleep 5

# Run generator
./generator

# Run sorter
./sorter

echo "Pipeline complete"