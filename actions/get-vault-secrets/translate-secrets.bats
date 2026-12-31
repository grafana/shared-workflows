#!/usr/bin/env bats

# Set up test environment
setup() {
	export VERSION="v1"
	export REPO="grafana/myrepo"
	export REPO_OWNER="grafana"
	export GITHUB_OUTPUT="secrets_output.txt"
	export COMMON_SECRETS="SECRET1=secret1:key1
SECRET2=subfolder/secret2:key2"
	export REPO_SECRETS="SECRET3=secret3:key3
SECRET4=subfolder/secret4:key4
"
}

# Clean up temporary files after tests
teardown() {
	rm -f "$GITHUB_OUTPUT"
}

# $1 is the expected error, the rest are inputs as NAME=value.
assert_rejected() {
	local error=$1
	shift
	run env "$@" ./translate-secrets.bash
	[ "$status" -ne 0 ]
	[[ "${lines[0]}" = *"$error"* ]]
	[ ! -s "$GITHUB_OUTPUT" ]
}

@test "Check if REPO environment variable is set" {
	REPO="" run ./translate-secrets.bash
	[ "$status" -ne 0 ]
	[ "${lines[0]}" = "Error: REPO environment variable is not set." ]
}

@test "Check if GITHUB_OUTPUT environment variable is set" {
	GITHUB_OUTPUT="" run ./translate-secrets.bash
	[ "$status" -ne 0 ]
	[ "${lines[0]}" = "Error: GITHUB_OUTPUT environment variable is not set." ]
}

@test "Translate secrets (v1 schema uses the ci mount)" {
	run ./translate-secrets.bash
	echo "$output" >&3
	[ "$status" -eq 0 ]
	[ "$output" = "Secrets that will be queried from Vault:
ci/data/common/secret1 key1 | SECRET1;
ci/data/common/subfolder/secret2 key2 | SECRET2;
ci/data/repo/grafana/myrepo/secret3 key3 | SECRET3;
ci/data/repo/grafana/myrepo/subfolder/secret4 key4 | SECRET4;" ]

	echo -e "\nGITHUB_OUTPUT:\n$(cat "$GITHUB_OUTPUT")" >&3
	[ "$(cat "$GITHUB_OUTPUT")" = "secrets<<EOF
ci/data/common/secret1 key1 | SECRET1;
ci/data/common/subfolder/secret2 key2 | SECRET2;
ci/data/repo/grafana/myrepo/secret3 key3 | SECRET3;
ci/data/repo/grafana/myrepo/subfolder/secret4 key4 | SECRET4;
EOF
tier=prod" ]
}

@test "Translate secrets (v2 schema uses the ci-<owner> mount)" {
	VERSION="v2" run ./translate-secrets.bash
	echo "$output" >&3
	[ "$status" -eq 0 ]
	[ "$output" = "Secrets that will be queried from Vault:
ci-grafana/data/common/secret1 key1 | SECRET1;
ci-grafana/data/common/subfolder/secret2 key2 | SECRET2;
ci-grafana/data/repo/grafana/myrepo/secret3 key3 | SECRET3;
ci-grafana/data/repo/grafana/myrepo/subfolder/secret4 key4 | SECRET4;" ]

	echo -e "\nGITHUB_OUTPUT:\n$(cat "$GITHUB_OUTPUT")" >&3
	[ "$(cat "$GITHUB_OUTPUT")" = "secrets<<EOF
ci-grafana/data/common/secret1 key1 | SECRET1;
ci-grafana/data/common/subfolder/secret2 key2 | SECRET2;
ci-grafana/data/repo/grafana/myrepo/secret3 key3 | SECRET3;
ci-grafana/data/repo/grafana/myrepo/subfolder/secret4 key4 | SECRET4;
EOF
tier=prod" ]
}

@test "Check if REPO_OWNER environment variable is set for v2" {
	VERSION="v2" REPO_OWNER="" run ./translate-secrets.bash
	[ "$status" -ne 0 ]
	[ "${lines[0]}" = "Error: REPO_OWNER environment variable is not set." ]
}

@test "Only repo paths determine the tier" {
	for REPO_SECRETS in "" "A=open/service:key B=open/other:key"; do
		run ./translate-secrets.bash
		[ "$status" -eq 0 ]
		grep -qx tier=open "$GITHUB_OUTPUT"
		: > "$GITHUB_OUTPUT"
	done
	REPO_SECRETS="A=openly/service:key B=open/other:key" run ./translate-secrets.bash
	[ "$status" -eq 0 ]
	grep -qx tier=prod "$GITHUB_OUTPUT"
}

@test "Reject a malformed mapping after a valid one" {
	REPO_SECRETS="A=open/service:key broken" run ./translate-secrets.bash
	[ "$status" -ne 0 ]
	[ ! -s "$GITHUB_OUTPUT" ]
}

@test "Translate operation secrets" {
	run env COMMON_SECRETS= REPO_SECRETS= OPERATION=publish_plugin OPERATION_SECRETS="A=token:prod
B=sub/token:key" ./translate-secrets.bash
	[ "$status" -eq 0 ]
	[ "$(cat "$GITHUB_OUTPUT")" = "secrets<<EOF
ci/data/operations/publish_plugin/token prod | A;
ci/data/operations/publish_plugin/sub/token key | B;
EOF
tier=operation" ]
}

@test "Reject an operation without secrets, and the reverse" {
	local none=(COMMON_SECRETS= REPO_SECRETS=)
	assert_rejected "must be set together" "${none[@]}" OPERATION=publish_plugin
	assert_rejected "must be set together" "${none[@]}" OPERATION_SECRETS=A=token:key
	assert_rejected "operation_secrets is empty" "${none[@]}" OPERATION=publish_plugin OPERATION_SECRETS=$' \n'
}

@test "Reject operation secrets next to common or repo secrets" {
	local operation=(OPERATION=publish_plugin OPERATION_SECRETS=A=token:key)
	assert_rejected "cannot be combined" "${operation[@]}" COMMON_SECRETS=
	assert_rejected "cannot be combined" "${operation[@]}" REPO_SECRETS=
}

@test "Reject operation secrets on v2" {
	assert_rejected "only supported with version v1" COMMON_SECRETS= REPO_SECRETS= VERSION=v2 \
		OPERATION=publish_plugin OPERATION_SECRETS=A=token:key
}

@test "Reject an invalid operation name" {
	for name in ".." "../common" "a/b" "a b" "*"; do
		assert_rejected "invalid operation name" COMMON_SECRETS= REPO_SECRETS= OPERATION="$name" OPERATION_SECRETS=A=token:key
	done
}
