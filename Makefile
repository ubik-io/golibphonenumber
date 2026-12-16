.PHONY: generate_proto generate_metadata distupdate update update_metadata test

# Google's release to take the metadata from:
# https://github.com/google/libphonenumber/releases
GOOGLE_VERSION ?= v9.0.45

WHOAMI=$(shell whoami)

SED_I = sed -i
ifeq ($(shell uname -s), Darwin)
    SED_I = sed -i ''
endif

default: update

generate_proto:
	docker run --rm -v $(PWD):$(PWD) -w $(PWD) znly/protoc -I. --go_out=Mgoogle/protobuf/field_mask.proto=github.com/google/go-genproto/protobuf/field_mask,plugins=grpc:./ ./google_libphonenumber/resources/*.proto
	mv ./google_libphonenumber/resources/*.pb.go ./
	$(SED_I) -E 's/package i18n_phonenumbers/package golibphonenumber/g' $(shell ls *.pb.go)

# metagen.go only, no docker needed
generate_metadata:
	awk '/static const unsigned char/ { show=1 } show; /}/ { show=0 }' ./google_libphonenumber/cpp/src/phonenumbers/metadata.cc | tail -n +2 | sed '$$d' | sed -E 's/([^,])$$/\1,/g' | awk 'BEGIN{print "package golibphonenumber\nvar metaData = []byte{"}; {print}; END{print "}"}' > metagen.go
	go fmt ./metagen.go

distupdate:
	rm -rf ./google_libphonenumber
	git clone --depth 1 --branch $(GOOGLE_VERSION) https://github.com/google/libphonenumber.git ./google_libphonenumber/

update: distupdate generate_proto generate_metadata

# Enough when resources/*.proto did not change since the last update
update_metadata: distupdate generate_metadata

test:
	go test ./...