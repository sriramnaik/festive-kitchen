.PHONY: build-GetSlotsFunction build-PlaceOrderFunction

build-GetSlotsFunction:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags lambda.norpc -o "$(ARTIFACTS_DIR)/bootstrap" ./cmd/get_slots

build-PlaceOrderFunction:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags lambda.norpc -o "$(ARTIFACTS_DIR)/bootstrap" ./cmd/place_order
