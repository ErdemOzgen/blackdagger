.DEFAULT_GOAL := check
.PHONY: check
check:
	python3 -B -m unittest -v test_distribution
.PHONY: run run-server run-server-https run-scheduler test test-coverage lint build certs swagger

##############################################################################
# Arguments
##############################################################################

VERSION=2.0.0

##############################################################################
# Variables
##############################################################################

# This Makefile's directory
SCRIPT_DIR=$(abspath $(dir $(lastword $(MAKEFILE_LIST))))

# Directories for miscellaneous files for the local environment
LOCAL_DIR=$(SCRIPT_DIR)/.local
LOCAL_BIN_DIR=$(LOCAL_DIR)/bin

# Configuration directory
CONFIG_DIR=$(SCRIPT_DIR)/config

# Local build settings
BIN_DIR=$(SCRIPT_DIR)/bin
LDFLAGS=-X 'main.version=$(VERSION)'

# Application name
APP_NAME=blackdagger

# Arguments for the tests
GOTESTSUM_ARGS=--format=standard-quiet
GO_TEST_FLAGS=-v --race

# Frontend directories

FE_DIR=./internal/frontend
FE_GEN_DIR=${FE_DIR}/gen
FE_ASSETS_DIR=${FE_DIR}/assets
FE_BUILD_DIR=./ui/dist
FE_BUNDLE_JS=${FE_ASSETS_DIR}/bundle.js

# Colors for the output

COLOR_GREEN=\033[0;32m
COLOR_RESET=\033[0m
COLOR_RED=\033[0;31m

# Go packages for the tools

PKG_swagger=github.com/go-swagger/go-swagger/cmd/swagger
PKG_golangci_lint=github.com/golangci/golangci-lint/cmd/golangci-lint
PKG_gotestsum=gotest.tools/gotestsum
PKG_gomerger=github.com/yohamta/gomerger
PKG_addlicense=github.com/google/addlicense

# Certificates for the development environment

CERTS_DIR=${LOCAL_DIR}/certs

DEV_CERT_SUBJ_CA="/C=TR/ST=ASIA/L=TOKYO/O=DEV/OU=blackdagger/CN=*.blackdagger.dev/emailAddress=ca@dev.com"
DEV_CERT_SUBJ_SERVER="/C=TR/ST=ASIA/L=TOKYO/O=DEV/OU=SERVER/CN=*.server.dev/emailAddress=server@dev.com"
DEV_CERT_SUBJ_CLIENT="/C=TR/ST=ASIA/L=TOKYO/O=DEV/OU=CLIENT/CN=*.client.dev/emailAddress=client@dev.com"
DEV_CERT_SUBJ_ALT="subjectAltName=DNS:localhost"

CA_CERT_FILE=${CERTS_DIR}/ca-cert.pem
CA_KEY_FILE=${CERTS_DIR}/ca-key.pem
SERVER_CERT_REQ=${CERTS_DIR}/server-req.pem
SERVER_CERT_FILE=${CERTS_DIR}/server-cert.pem
SERVER_KEY_FILE=${CERTS_DIR}/server-key.pem
CLIENT_CERT_REQ=${CERTS_DIR}/client-req.pem
CLIENT_CERT_FILE=${CERTS_DIR}/client-cert.pem
CLIENT_KEY_FILE=${CERTS_DIR}/client-key.pem
OPENSSL_CONF=${CONFIG_DIR}/openssl.local.conf

##############################################################################
# Targets
##############################################################################

# run starts the frontend server and the scheduler.
run: ${FE_BUNDLE_JS}
	@echo "${COLOR_GREEN}Starting the frontend server and the scheduler...${COLOR_RESET}"
	@go run . start-all

# server build the binary and start the server.
run-server: golangci-lint build-bin
	@echo "${COLOR_GREEN}Starting the server...${COLOR_RESET}"
	${LOCAL_BIN_DIR}/${APP_NAME} server

# scheduler build the binary and start the scheduler.
run-scheduler: golangci-lint build-bin
	@echo "${COLOR_GREEN}Starting the scheduler...${COLOR_RESET}"
	${LOCAL_BIN_DIR}/${APP_NAME} scheduler

# check if the frontend assets are built.
${FE_BUNDLE_JS}:
	@echo "${COLOR_RED}Error: frontend assets are not built.${COLOR_RESET}"
	@echo "${COLOR_RED}Please run 'make build-ui' before starting the server.${COLOR_RESET}"

# https starts the server with the HTTPS protocol.
run-server-https: ${SERVER_CERT_FILE} ${SERVER_KEY_FILE}
	@echo "${COLOR_GREEN}Starting the server with HTTPS...${COLOR_RESET}"
	@blackdagger_CERT_FILE=${SERVER_CERT_FILE} \
		blackdagger_KEY_FILE=${SERVER_KEY_FILE} \
		go run . start-all

# test runs all tests.
test:
	@echo "${COLOR_GREEN}Running tests...${COLOR_RESET}"
	@GOBIN=${LOCAL_BIN_DIR} go install ${PKG_gotestsum}
	@go clean -testcache
	@${LOCAL_BIN_DIR}/gotestsum ${GOTESTSUM_ARGS} -- ${GO_TEST_FLAGS} ./...

# test-coverage runs all tests with coverage.
test-coverage:
	@echo "${COLOR_GREEN}Running tests with coverage...${COLOR_RESET}"
	@GOBIN=${LOCAL_BIN_DIR} go install ${PKG_gotestsum}
	@${LOCAL_BIN_DIR}/gotestsum ${GOTESTSUM_ARGS} -- ${GO_TEST_FLAGS} -coverprofile="coverage.txt" -covermode=atomic ./...

# open-coverage opens the coverage file
open-coverage:
	@go tool cover -html=coverage.txt

# lint runs the linter.
lint: golangci-lint

# api generates the swagger server code.
api: clean-swagger gen-swagger

# certs generates the certificates to use in the development environment.
certs: ${CERTS_DIR} ${SERVER_CERT_FILE} ${CLIENT_CERT_FILE} certs-check

# build build the binary.
build: build-ui build-bin

# gomerger merges all go files into a single file.
gomerger: ${LOCAL_DIR}/merged
	@echo "${COLOR_GREEN}Merging Go files...${COLOR_RESET}"
	@rm -f ${LOCAL_DIR}/merged/merged_project.go
	@GOBIN=${LOCAL_BIN_DIR} go install ${PKG_gomerger}
	@${LOCAL_BIN_DIR}/gomerger .
	@mv merged_project.go ${LOCAL_DIR}/merged/

${LOCAL_DIR}/merged:
	@mkdir -p ${LOCAL_DIR}/merged

# addlicnese adds license header to all files.
addlicense:
	@echo "${COLOR_GREEN}Adding license headers...${COLOR_RESET}"
	@GOBIN=${LOCAL_BIN_DIR} go install ${PKG_addlicense}
	@${LOCAL_BIN_DIR}/addlicense \
		-ignore "**/node_modules/**" \
		-ignore "./**/gen/**" \
		-ignore "Dockerfile" \
		-ignore "ui/*" \
		-ignore "ui/**/*" \
		-ignore "bin/*" \
		-ignore "local/*" \
		-ignore "docs/**" \
		-ignore "**/examples/*" \
		-ignore ".github/*" \
		-ignore ".github/**/*" \
		-ignore ".*" \
		-ignore "**/*.yml" \
		-ignore "**/*.yaml" \
		-ignore "**/filenotify/*" \
		-ignore "**/testdata/**" \
		-c "The Blackdagger Authors" \
		-f scripts/header.txt \
		.

##############################################################################
# Internal targets
##############################################################################

# build-bin builds the unified cross-platform BlackDagger binary (bin/blackdagger + bin/management alias).
build-bin:
	@echo "${COLOR_GREEN}Building unified BlackDagger binary...${COLOR_RESET}"
	@mkdir -p ${BIN_DIR}
	@go build -trimpath -buildvcs=false -ldflags="-s -w" -o ${BIN_DIR}/${APP_NAME} ./cmd/management
	@cp ${BIN_DIR}/${APP_NAME} ${BIN_DIR}/management

# build-classic builds the legacy Unix Classic scheduler/CLI binary separately.
build-classic:
	@echo "${COLOR_GREEN}Building legacy Classic binary...${COLOR_RESET}"
	@mkdir -p ${BIN_DIR}
	@go build -ldflags="$(LDFLAGS)" -o ${BIN_DIR}/${APP_NAME}-classic .

# build-ui builds the frontend codes.
build-ui:
	@echo "${COLOR_GREEN}Building UI...${COLOR_RESET}"
	@cd ui; \
		yarn && yarn build
	@echo "${COLOR_GREEN}Copying UI assets...${COLOR_RESET}"
	@rm -f ${FE_ASSETS_DIR}/*
	@cp ${FE_BUILD_DIR}/* ${FE_ASSETS_DIR}

# golangci-lint run linting tool.
golangci-lint:
	@echo "${COLOR_GREEN}Running linter...${COLOR_RESET}"
	@GOBIN=${LOCAL_BIN_DIR} go install $(PKG_golangci_lint)
	@${LOCAL_BIN_DIR}/golangci-lint run ./...

# clean-swagger removes generated go files for swagger.
clean-swagger:
	@echo "${COLOR_GREEN}Cleaning the swagger files...${COLOR_RESET}"
	@rm -rf ${FE_GEN_DIR}/restapi/models
	@rm -rf ${FE_GEN_DIR}/restapi/operations

# gen-swagger generates go files for the API schema.
gen-swagger:
	@echo "${COLOR_GREEN}Generating the swagger server code...${COLOR_RESET}"
	@GOBIN=${LOCAL_BIN_DIR} go install $(PKG_swagger)
	@${LOCAL_BIN_DIR}/swagger validate ./api.v1.yaml
	@${LOCAL_BIN_DIR}/swagger generate server -t ${FE_GEN_DIR} --server-package=restapi --exclude-main -f ./api.v1.yaml
	@go mod tidy

##############################################################################
# Certificates
##############################################################################

${CA_CERT_FILE}:
	@echo "${COLOR_GREEN}Generating CA certificates...${COLOR_RESET}"
	@openssl req -x509 -newkey rsa:4096 \
		-nodes -days 365 -keyout ${CA_KEY_FILE} \
		-out ${CA_CERT_FILE} \
		-subj "$(DEV_CERT_SUBJ_CA)"

${SERVER_KEY_FILE}:
	@echo "${COLOR_GREEN}Generating server key...${COLOR_RESET}"
	@openssl req -newkey rsa:4096 -nodes -keyout ${SERVER_KEY_FILE} \
		-out ${SERVER_CERT_REQ} \
		-subj "$(DEV_CERT_SUBJ_SERVER)"

${SERVER_CERT_FILE}: ${CA_CERT_FILE} ${SERVER_KEY_FILE}
	@echo "${COLOR_GREEN}Generating server certificate...${COLOR_RESET}"
	@openssl x509 -req -in ${SERVER_CERT_REQ} -CA ${CA_CERT_FILE} -CAkey ${CA_KEY_FILE} \
		-CAcreateserial -out ${SERVER_CERT_FILE} \
		-extfile ${OPENSSL_CONF}

${CLIENT_KEY_FILE}:
	@echo "${COLOR_GREEN}Generating client key...${COLOR_RESET}"
	@openssl req -newkey rsa:4096 -nodes -keyout ${CLIENT_KEY_FILE} \
		-out ${CLIENT_CERT_REQ} \
		-subj "$(DEV_CERT_SUBJ_CLIENT)"

${CLIENT_CERT_FILE}: ${CA_CERT_FILE} ${CLIENT_KEY_FILE}
	@echo "${COLOR_GREEN}Generating client certificate...${COLOR_RESET}"
	@openssl x509 -req -in ${CLIENT_CERT_REQ} -days 60 -CA ${CA_CERT_FILE} \
		-CAkey ${CA_KEY_FILE} -CAcreateserial -out ${CLIENT_CERT_FILE} \
		-extfile ${OPENSSL_CONF}

${CERTS_DIR}:
	@echo "${COLOR_GREEN}Creating the certificates directory...${COLOR_RESET}"
	@mkdir -p ${CERTS_DIR}

certs-check:
	@echo "${COLOR_GREEN}Checking CA certificate...${COLOR_RESET}"
	@openssl x509 -in ${SERVER_CERT_FILE} -noout -text

.PHONY: blackdagger windows-management linux-management management build-classic
blackdagger: management
windows-management:
	python3 -B acceptance/build.py windows
linux-management:
	python3 -B acceptance/build.py linux
management:
	python3 -B acceptance/build.py host

.PHONY: test-management test-distribution test-navigation
test-management: management
	go test -race -count=1 ./cmd/management ./internal/gottyview ./internal/management ./internal/atomicfile ./internal/persistence/filecache
	node --test acceptance/ui.test.mjs
	cd .. && python3 -B blackdagger/acceptance/smoke.py blackdagger/bin/management -v
	cd .. && python3 -B blackdagger/acceptance/contracts.py blackdagger/bin/management -v
test-distribution:
	python3 -B acceptance/distribution.py
test-navigation: management
	cd .. && node blackdagger/acceptance/navigation.cjs

.PHONY: test-operations test-system-terminal test-system-terminal-docker
test-operations: management
	cd .. && node blackdagger/acceptance/operations.cjs artifacts/operations-host
test-system-terminal: management
	go test -race -count=1 ./internal/frontend/server ./internal/gottyview ./internal/management -run 'Test(SystemTerminal|GoTTY)'
	cd .. && node blackdagger/acceptance/system_terminal.cjs
test-system-terminal-docker:
	python3 -B acceptance/system_terminal_docker.py

.PHONY: test-library test-mcp-clients test-classic test-workspace
test-workspace: build-bin management
	cd .. && node blackdagger/acceptance/workspace.cjs
test-library:
	python3 -B acceptance/library.py
	go test -count=1 ./internal/management -run 'Test(OfflineLibrary|CalculationLimits)$$'
test-mcp-clients: management
	cd .. && python3 -B blackdagger/acceptance/mcp_clients.py
	cd .. && python3 -B blackdagger/acceptance/mcp_clients.py --http
test-classic: build-bin
	cd .. && node blackdagger/acceptance/classic.cjs
