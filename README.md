# Deployagram Go Don't Forget Demo (Ginkgo, httptest, kafka-go)

A Go consumer that reads book suggestions from a Kafka topic and emails each one to the Emailer. It is the Go
port of the Node.js Don't Forget demo, with the tests written in Ginkgo and Gomega and the kafka-go client. The
Emailer is an `httptest` double, reached through the Deployagram HTTP Proxy. Each test runs against a real Kafka
broker and Confluent Schema Registry in Docker. This demo and `deployagram-go-dontforget-gotest-mockgen-franzgo-demo`
together cover both Kafka clients and both test styles.

## What it does

The application joins the consumer group `boot-dont-forget` and reads the topic from its first message. For each
message it decodes the Avro value with the Schema Registry, builds the email, and sends it with
`POST /Emailer/email`. The topic is the cross-org name `ORG_ctm_01m1j08sx96792d2tysabvyadp__COLON__SuppliedSuggestionsTopic`,
where `__COLON__` stands in for `:`.

## Project layout

```
dontforget/           the application: the consumer (kafka-go), the email builder, the Emailer client
cmd/dontforget/       starts the consumer, from environment settings
internal/registry/    Avro encoding and decoding in the Confluent wire format
test/
    main_test.go                  TestMain: starts the Collector, then the Kafka stack; startApplication
    suggestion_processing_test.go Ginkgo specs: a message on Kafka produces one email
    emailer_double_test.go        the Emailer double, listening on every interface for the Proxy
    kafka_support_test.go         creates topics and produces messages
    support_test.go               the sample suggestion, the expected email, the schema path
    resources/dont_forget_message.avsc
```

## Git history

1. `Add failing Ginkgo tests for Don't Forget (kafka-go)`: the specs, before any application code.
2. `Add the Don't Forget application (kafka-go); the Ginkgo tests pass`: the application, with a real Kafka stack
   and the double called directly, and no Deployagram code.
3. The Deployagram commit: the Proxy routes the application's Emailer calls to the double, the reader reports each
   message, and each spec's end is marked by the `ginkgo` adapter.

## Run the application

```bash
KAFKA_BROKERS=localhost:9092 SCHEMA_REGISTRY_URL=http://localhost:8081 EMAILER_BASE_URL=http://localhost:9001 \
  go run ./cmd/dontforget
```

## Build

```bash
GOWORK=off go build ./...
```

## Run the tests

The tests need Docker, the images `confluentinc/cp-kafka:7.6.1`, `confluentinc/cp-schema-registry:7.6.1` and the
Deployagram Collector and Proxy images. The licence files `.env` and `.deployagram` are kept out of git. Copy them
from the Node Don't Forget demo, which is the same application and user. Licences expire, so check the date first.

```bash
set -a; source .env; set +a
go test ./test -v
```

## Deployagram instrumentation

* `TestMain` calls `gotest.MainWith`, starts the Kafka stack after the Collector, and configures the Collector with
  `kafka-stack`.
* The reader is wrapped with `kafka-kafkago`, so each message is reported before the handler runs.
* `deployagram-go/ginkgo`'s `Instrument` posts the routing before each spec and marks each spec's end as
  `SuggestionProcessingTest.<It text>`. Ginkgo has no per-test cleanup, so the adapter uses `AfterEach`.
* The Emailer double listens on `0.0.0.0` so the Proxy, in Docker, can reach it through `host.docker.internal`.

## Known limits

* The `deployagram-go` packages are pinned to their published versions, so this repository can be checked out alone.
* The Ginkgo adapter's `Instrument` is verified by this demo's live run, not by unit tests in the library.

## License Files

You will need to obtain a license to be able to use Deployagram. This can be done through the deployagram.com site.
