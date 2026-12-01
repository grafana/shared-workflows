#!/usr/bin/env bats

setup() {
	export SECRETS=""
	# Built in two parts so that secret scanners do not match the test fixture.
	export FAKE_GCP_API_KEY="AIza""SyA1234567890abcdefghijklmnopqrstuv"
}

@test "No secrets to inspect" {
	run ./detect-cloud-credentials.bash
	[ "$status" -eq 0 ]
	[ "$output" = "No secrets to inspect." ]
}

@test "Invalid JSON is reported but does not fail" {
	SECRETS="not-json" run ./detect-cloud-credentials.bash
	[ "$status" -eq 0 ]
	[[ "$output" == *"Cloud credential check skipped"* ]]
}

@test "Harmless secrets produce no warning" {
	SECRETS='{"PASSWORD":"hunter2","TOKEN":"ghp_abcdefghijklmnopqrstuvwxyz0123456789"}' run ./detect-cloud-credentials.bash
	[ "$status" -eq 0 ]
	[ "$output" = "No static cloud provider credentials detected." ]
}

@test "AWS access key ID is detected" {
	SECRETS='{"MY_KEY":"AKIAIOSFODNN7EXAMPLE"}' run ./detect-cloud-credentials.bash
	[ "$status" -eq 0 ]
	[[ "$output" == *"The secret MY_KEY looks like a AWS access key ID"* ]]
	[[ "$output" == *"Detected 1 possible"* ]]
}

@test "AWS secret access key is detected by name and shape" {
	SECRETS='{"AWS_SECRET_ACCESS_KEY":"wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"}' run ./detect-cloud-credentials.bash
	[ "$status" -eq 0 ]
	[[ "$output" == *"looks like a AWS secret access key"* ]]
}

@test "GCP service account key is detected" {
	SECRETS='{"GCP_SA":"{\"type\": \"service_account\", \"project_id\": \"test\"}"}' run ./detect-cloud-credentials.bash
	[ "$status" -eq 0 ]
	[[ "$output" == *"looks like a GCP service account key"* ]]
}

@test "GCP API key is detected" {
	SECRETS="{\"GCP_API_KEY\":\"${FAKE_GCP_API_KEY}\"}" run ./detect-cloud-credentials.bash
	[ "$status" -eq 0 ]
	[[ "$output" == *"looks like a GCP API key"* ]]
}

@test "Azure storage connection string is detected" {
	SECRETS='{"AZ_CONN":"DefaultEndpointsProtocol=https;AccountName=test;AccountKey=abc123==;EndpointSuffix=core.windows.net"}' run ./detect-cloud-credentials.bash
	[ "$status" -eq 0 ]
	[[ "$output" == *"looks like a Azure storage connection string"* ]]
}

@test "Azure client secret is detected by name and shape" {
	SECRETS='{"AZURE_CLIENT_SECRET":"abcDEF~1234567890_abcdefghijklmnopq.rs"}' run ./detect-cloud-credentials.bash
	[ "$status" -eq 0 ]
	[[ "$output" == *"looks like a Azure client secret"* ]]
}

@test "Secret values are never printed" {
	SECRETS='{"MY_KEY":"AKIAIOSFODNN7EXAMPLE"}' run ./detect-cloud-credentials.bash
	[ "$status" -eq 0 ]
	[[ "$output" != *"AKIAIOSFODNN7EXAMPLE"* ]]
}

@test "Several credentials are counted" {
	SECRETS="{\"A\":\"AKIAIOSFODNN7EXAMPLE\",\"B\":\"${FAKE_GCP_API_KEY}\",\"C\":\"plain\"}" run ./detect-cloud-credentials.bash
	[ "$status" -eq 0 ]
	[[ "$output" == *"Detected 2 possible"* ]]
}
