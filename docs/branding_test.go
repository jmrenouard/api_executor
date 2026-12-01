package docs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSVGAssetsAreValidXMLAndREADMEIncludesBranding(t *testing.T) {
	svgFiles := []string{
		"assets/logo.svg",
		"assets/header-banner.svg",
	}

	for _, path := range svgFiles {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("failed to read %s: %v", path, err)
		}
		if !strings.Contains(string(raw), "<svg") {
			t.Fatalf("expected %s to contain <svg root element", path)
		}

		decoder := xml.NewDecoder(bytes.NewReader(raw))
		for {
			_, err := decoder.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("invalid XML in %s: %v", path, err)
			}
		}
	}

	readmeBytes, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatalf("failed to read ../README.md: %v", err)
	}
	readme := string(readmeBytes)

	requiredMarkers := []string{
		"docs/assets/header-banner.svg",
		"docs/assets/logo.svg",
		"HTTPS / TLS 1.3",
		"action_calls_total",
		"action_calls_ok_total",
		"action_calls_error_total",
		"action_calls_failure_total",
		"Ubuntu",
		"RedHat",
		"Service Accounts",
		"db-exposure",
		"/api/v1/mcp",
		"docs/ACTION_LOGBOOK.md",
		"docs/RCA_REGISTER.md",
	}

	for _, marker := range requiredMarkers {
		if !strings.Contains(readme, marker) {
			t.Errorf("expected README.md to contain %q", marker)
		}
	}
	if !strings.Contains(readme, "redhat-rpm-qa") || strings.Contains(readme, "redhat-rpm-packages") {
		t.Errorf("expected README.md to reference real preset name redhat-rpm-qa instead of redhat-rpm-packages")
	}

	rootDockerfile, err := os.ReadFile("../Dockerfile")
	if err != nil {
		t.Fatalf("failed to read ../Dockerfile: %v", err)
	}
	rootDF := string(rootDockerfile)
	for _, marker := range []string{"/app/certs", "chown -R appuser:appgroup /app", "--from=builder /app/plugins ./plugins"} {
		if !strings.Contains(rootDF, marker) {
			t.Errorf("expected root Dockerfile to contain %q", marker)
		}
	}

	if SwaggerInfo.Title == "" {
		t.Errorf("expected SwaggerInfo.Title to be initialized")
	}
}

func TestDockerHygieneAndIgnoreRules(t *testing.T) {
	// 1. Verify root .dockerignore exists and excludes required patterns
	dockerignoreBytes, err := os.ReadFile("../.dockerignore")
	if err != nil {
		t.Fatalf("failed to read ../.dockerignore: %v", err)
	}
	dockerignore := string(dockerignoreBytes)
	requiredIgnores := []string{
		".git",
		".worktrees",
		".agents",
		"bin/",
		"tmp/",
		"*.db",
		"*.sqlite*",
		"*.log",
		".vscode/",
		".idea/",
	}
	for _, pattern := range requiredIgnores {
		if !strings.Contains(dockerignore, pattern) {
			t.Errorf("expected .dockerignore to contain %q", pattern)
		}
	}

	// 2. Verify root Dockerfile layer caching optimization
	rootDockerfile, err := os.ReadFile("../Dockerfile")
	if err != nil {
		t.Fatalf("failed to read ../Dockerfile: %v", err)
	}
	rootDF := string(rootDockerfile)
	modDownloadIdx := strings.Index(rootDF, "RUN go mod download")
	copyAllIdx := strings.Index(rootDF, "COPY . .")
	if modDownloadIdx == -1 {
		t.Errorf("expected root Dockerfile to contain 'RUN go mod download'")
	}
	if copyAllIdx == -1 {
		t.Errorf("expected root Dockerfile to contain 'COPY . .'")
	}
	if modDownloadIdx > copyAllIdx {
		t.Errorf("expected 'RUN go mod download' to appear before 'COPY . .'")
	}

	// 3. Verify docker/Dockerfile.redhat installs curl for container healthcheck
	redhatDockerfile, err := os.ReadFile("../docker/Dockerfile.redhat")
	if err != nil {
		t.Fatalf("failed to read ../docker/Dockerfile.redhat: %v", err)
	}
	redhatDF := string(redhatDockerfile)
	for _, marker := range []string{"ca-certificates", "curl-minimal", "procps-ng", "iproute"} {
		if !strings.Contains(redhatDF, marker) {
			t.Errorf("expected docker/Dockerfile.redhat to install %q", marker)
		}
	}
}

func TestAgentRulesConsolidationAndDeduplication(t *testing.T) {
	// Verify that redundant workflow rule files (git-workflow.md, github-workflow.md) have been removed
	// and that atomic-workflow.md serves as canonical.
	rulesDir := "../.agents/rules"
	entries, err := os.ReadDir(rulesDir)
	if err != nil {
		t.Fatalf("failed to read %s: %v", rulesDir, err)
	}

	expectedFiles := map[string]bool{
		"atomic-workflow.md":    true,
		"english-only.md":       true,
		"project-governance.md": true,
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !expectedFiles[entry.Name()] {
			t.Errorf("unexpected file in .agents/rules: %s (expected only deduplicated rules)", entry.Name())
		}
	}

	for expected := range expectedFiles {
		path := filepath.Join(rulesDir, expected)
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected canonical rule file %s to exist: %v", expected, err)
		}
	}

	atomicWorkflowBytes, err := os.ReadFile(filepath.Join(rulesDir, "atomic-workflow.md"))
	if err != nil {
		t.Fatalf("failed to read atomic-workflow.md: %v", err)
	}
	content := string(atomicWorkflowBytes)
	for _, marker := range []string{
		"One Correction / Feature = One Issue = One Branch = One PR = One Merge",
		"Complete 8-Step GitHub Lifecycle per Atomic Item",
		"Open an Atomic GitHub Issue",
		"Create a Dedicated Atomic Branch",
		"TDD Implementation & Verification",
		"Update Governance Registers",
		"Atomic Commit & Push",
		"Open Atomic Pull Request",
		"Merge Pull Request",
		"Close Issue with Summary Comment",
	} {
		if !strings.Contains(content, marker) {
			t.Errorf("expected atomic-workflow.md to contain marker %q", marker)
		}
	}
}

func TestReleaseWorkflowChecksumDeliverablesAndREADMEHygiene(t *testing.T) {
	// 1. Verify .github/workflows/release.yml standardizes checksum deliverables
	workflowBytes, err := os.ReadFile("../.github/workflows/release.yml")
	if err != nil {
		t.Fatalf("failed to read ../.github/workflows/release.yml: %v", err)
	}
	workflow := string(workflowBytes)

	requiredWorkflowMarkers := []string{
		"permissions:\n  contents: read",
		"publish-github-release:",
		"contents: write",
		"if: startsWith(github.ref, 'refs/tags/v') || github.event_name == 'release' || github.event_name == 'workflow_dispatch'",
		"shopt -s nullglob",
		"archives=(api_executor-*.tar.gz api_executor-*.zip)",
		"if [ ${#archives[@]} -eq 0 ]; then",
		`sha256sum "$file" > "${file}.sha256"`,
		`sha256sum "${archives[@]}" > SHA256SUMS.txt`,
		"sha256sum -c SHA256SUMS.txt",
		"ckfiles=(api_executor-*.sha256)",
		`sha256sum -c "$ckfile"`,
		"dist/api_executor-*.sha256",
		"dist/SHA256SUMS.txt",
		"cp .github/RELEASE_NOTES_VERIFICATION.md dist/RELEASE_NOTES_VERIFICATION.md",
		"body_path: dist/RELEASE_NOTES_VERIFICATION.md",
		"append_body: true",
		"fail_on_unmatched_files: false",
	}

	for _, marker := range requiredWorkflowMarkers {
		if !strings.Contains(workflow, marker) {
			t.Errorf("expected .github/workflows/release.yml to contain %q", marker)
		}
	}

	// 1b. Verify .github/RELEASE_NOTES_VERIFICATION.md formatting and contents
	notesBytes, err := os.ReadFile("../.github/RELEASE_NOTES_VERIFICATION.md")
	if err != nil {
		t.Fatalf("failed to read ../.github/RELEASE_NOTES_VERIFICATION.md: %v", err)
	}
	notes := string(notesBytes)

	requiredNotesMarkers := []string{
		"### Cryptographic Checksum Verification & Asset Integrity",
		"sha256sum -c SHA256SUMS.txt --ignore-missing",
		"sha256sum -c <archive-filename>.sha256",
		"shasum -a 256",
		"Get-FileHash $archive -Algorithm SHA256",
		"Select-String -Path .\\SHA256SUMS.txt -Pattern $archive",
	}
	for _, marker := range requiredNotesMarkers {
		if !strings.Contains(notes, marker) {
			t.Errorf("expected RELEASE_NOTES_VERIFICATION.md to contain %q", marker)
		}
	}

	if strings.Contains(notes, "[SHA256SUMS.txt](SHA256SUMS.txt)") {
		t.Errorf("RELEASE_NOTES_VERIFICATION.md contains broken relative asset link [SHA256SUMS.txt](SHA256SUMS.txt)")
	}

	// Ensure headings and code fences start at column 0 (no CommonMark indented code block collapse)
	for lineNum, line := range strings.Split(notes, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "```") {
			if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
				t.Errorf("line %d has leading whitespace before markdown token %q: %q", lineNum+1, trimmed, line)
			}
		}
	}

	// 2. Verify README.md hygiene (no hardcoded version-specific checksum matrices or hashes)
	readmeBytes, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatalf("failed to read ../README.md: %v", err)
	}
	readme := string(readmeBytes)

	bannedReadmeMarkers := []string{
		"#### Platform Artifact Matrix (v2.1.0)",
		"#### Official SHA-256 Checksums Manifest (v2.1.0)",
		"fe3151e0d38c18b128d97d39c2b07bc73fbce2ef13c66b486f0040ece11f0bff",
		"3e3499dea256f04f65d04bbe18e328314c07d30aa3249c662b52cc9d8f3610c2",
		"0416391a74ab35f8e738386803f1425881dced9e286a5d2c7864074fd41007af",
		"44472b648619187585727ddb97e8a140ae12eab700ffa3262cc513f15c2f9af3",
		"e136b9f36f82a78ddf83b704de5b0c6802363bb8fd643f4db53cbc230f054e11",
		"e50d18e9fa956e477b6e4776e72ba8014425704d987babd59456e653d3b0439d",
		"7a683f37173220cd1f8da7fdfe007e36e269fe417673d9e860658e9095a496ef",
	}

	for _, marker := range bannedReadmeMarkers {
		if strings.Contains(readme, marker) {
			t.Errorf("README.md must not contain hardcoded version checksum marker %q", marker)
		}
	}

	// Verify README.md contains templated verification guidelines
	requiredReadmeMarkers := []string{
		"SHA256SUMS.txt",
		"${ARCHIVE}.sha256",
		"$ARCHIVE.sha256",
		"github.com/jmrenouard/api_executor/releases",
	}
	for _, marker := range requiredReadmeMarkers {
		if !strings.Contains(readme, marker) {
			t.Errorf("README.md should contain generic verification reference %q", marker)
		}
	}

	// 3. Cryptographic simulation of checksum generation and validation
	tmpDir := t.TempDir()
	sampleArchives := map[string][]byte{
		"api_executor-v2.1.0-linux-amd64.tar.gz": []byte("linux-amd64 binary payload"),
		"api_executor-v2.1.0-windows-amd64.zip":  []byte("windows-amd64 binary payload"),
	}

	var manifestLines []string
	for filename, content := range sampleArchives {
		filePath := filepath.Join(tmpDir, filename)
		if err := os.WriteFile(filePath, content, 0644); err != nil {
			t.Fatalf("failed to write mock archive %s: %v", filename, err)
		}
		hash := sha256.Sum256(content)
		hashHex := hex.EncodeToString(hash[:])
		line := fmt.Sprintf("%s  %s", hashHex, filename)
		manifestLines = append(manifestLines, line)

		// Create individual .sha256 file
		shaPath := filePath + ".sha256"
		if err := os.WriteFile(shaPath, []byte(line+"\n"), 0644); err != nil {
			t.Fatalf("failed to write individual checksum file %s: %v", shaPath, err)
		}
	}

	manifestPath := filepath.Join(tmpDir, "SHA256SUMS.txt")
	manifestContent := strings.Join(manifestLines, "\n") + "\n"
	if err := os.WriteFile(manifestPath, []byte(manifestContent), 0644); err != nil {
		t.Fatalf("failed to write SHA256SUMS.txt: %v", err)
	}

	// Validate manifest parser format: 64-hex hash followed by two spaces and filename
	for _, line := range manifestLines {
		parts := strings.SplitN(line, "  ", 2)
		if len(parts) != 2 || len(parts[0]) != 64 {
			t.Errorf("invalid manifest line format: %q", line)
		}
		expectedContent, ok := sampleArchives[parts[1]]
		if !ok {
			t.Errorf("unexpected archive in manifest: %s", parts[1])
			continue
		}
		actualHash := sha256.Sum256(expectedContent)
		if parts[0] != hex.EncodeToString(actualHash[:]) {
			t.Errorf("hash mismatch for %s: expected %s, got %s", parts[1], hex.EncodeToString(actualHash[:]), parts[0])
		}
	}
}

func TestSecurityDocumentationAndWorkflowCompleteness(t *testing.T) {
	// 1. Verify root SECURITY.md exists and documents the API security audit, mitigations, and passing tests
	secBytes, err := os.ReadFile("../SECURITY.md")
	if err != nil {
		t.Fatalf("failed to read ../SECURITY.md: %v", err)
	}
	sec := string(secBytes)

	requiredSecurityMarkers := []string{
		"# API Security Audit, Threat Mitigations & Automated Verification (`SECURITY.md`)",
		"Complete API Surface & RBAC Security Matrix",
		"Authentication & Unauthorized Access Prevention (`401 Unauthorized`)",
		"Anti-Privilege Escalation & Unauthorized Additions (`403 Forbidden`)",
		"Injection & Sandbox Confinement (`400` / `403` / `404`)",
		"Multi-Layer DDoS, Rate-Limiting & Resource Exhaustion Protection",
		"IPRateLimiter",
		"MaxRequestBodyBytes",
		"413 Request Entity Too Large",
		"429 Too Many Requests",
		"TestAPISecurityAudit_UnauthorizedAccessMatrix",
		"TestAPISecurityAudit_PrivilegeEscalationAndForbiddenMutations",
		"TestAPISecurityAudit_InjectionAndConfinementPrevention",
		"TestAPISecurityAudit_DDoSRateLimitAndResourceExhaustion",
		".github/workflows/security.yml",
	}
	for _, marker := range requiredSecurityMarkers {
		if !strings.Contains(sec, marker) {
			t.Errorf("expected SECURITY.md to contain %q", marker)
		}
	}

	// 2. Verify .github/workflows/security.yml exists and runs automated security test suites with least privilege
	wfBytes, err := os.ReadFile("../.github/workflows/security.yml")
	if err != nil {
		t.Fatalf("failed to read ../.github/workflows/security.yml: %v", err)
	}
	wf := string(wfBytes)

	requiredWorkflowMarkers := []string{
		"name: Automated API Security Suite",
		"permissions:\n  contents: read",
		"TestAPISecurityAudit",
		"TestM2Adversarial",
		"TestTier2_Boundary",
	}
	for _, marker := range requiredWorkflowMarkers {
		if !strings.Contains(wf, marker) {
			t.Errorf("expected .github/workflows/security.yml to contain %q", marker)
		}
	}
}

func TestDockerPublishWorkflowCosignSigningAndLeastPrivilege(t *testing.T) {
	workflowPath := "../.github/workflows/docker-publish.yml"
	workflowBytes, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", workflowPath, err)
	}
	workflow := string(workflowBytes)

	// 1. Verify top-level permissions strictly enforce least-privilege (contents: read only)
	if !strings.Contains(workflow, "permissions:\n  contents: read") {
		t.Errorf("expected top-level permissions to enforce least-privilege 'contents: read'")
	}

	// Ensure top-level does NOT grant write permissions globally before jobs:
	jobsIdx := strings.Index(workflow, "jobs:")
	if jobsIdx == -1 {
		t.Fatalf("expected workflow to define 'jobs:' block")
	}
	topLevel := workflow[:jobsIdx]
	for _, forbidden := range []string{"id-token: write", "packages: write", "contents: write", "write-all"} {
		if strings.Contains(topLevel, forbidden) {
			t.Errorf("top-level permissions must NOT contain %q; write permissions must be scoped strictly to the publish job", forbidden)
		}
	}

	// 2. Verify job-level permissions scoped strictly to docker-hub-publish
	jobSection := workflow[jobsIdx:]
	requiredJobMarkers := []string{
		"docker-hub-publish:",
		"permissions:",
		"contents: read",
		"packages: write",
		"id-token: write",
	}
	for _, marker := range requiredJobMarkers {
		if !strings.Contains(jobSection, marker) {
			t.Errorf("expected docker-publish.yml job section to contain %q", marker)
		}
	}

	// 3. Verify presence of Sigstore Cosign installer step
	if !strings.Contains(jobSection, "sigstore/cosign-installer") {
		t.Errorf("expected workflow to contain 'sigstore/cosign-installer' step")
	}

	// 4. Verify build step has id: build-and-push so output digest is accessible
	if !strings.Contains(jobSection, "id: build-and-push") {
		t.Errorf("expected docker/build-push-action step to define 'id: build-and-push'")
	}

	// 5. Verify presence of Cosign signing command with --yes, xargs, and digest binding
	requiredSigningMarkers := []string{
		"cosign sign --yes",
		"steps.build-and-push.outputs.digest",
		"xargs -I {} cosign sign --yes {}@${DIGEST}",
	}
	for _, marker := range requiredSigningMarkers {
		if !strings.Contains(jobSection, marker) {
			t.Errorf("expected job section to contain %q for cryptographic signing", marker)
		}
	}
}

func TestRootlessContainerSandboxManifestsAndDockerfiles(t *testing.T) {
	// 1. Verify all Dockerfiles enforce UID/GID 10001 and non-root USER
	dockerfiles := []string{"../Dockerfile", "../docker/Dockerfile.ubuntu", "../docker/Dockerfile.redhat"}
	for _, dfPath := range dockerfiles {
		content, err := os.ReadFile(dfPath)
		if err != nil {
			t.Fatalf("failed to read %s: %v", dfPath, err)
		}
		s := string(content)

		if !strings.Contains(s, "10001") {
			t.Errorf("expected %s to declare UID/GID 10001", dfPath)
		}
		if !strings.Contains(s, "USER 10001:10001") {
			t.Errorf("expected %s to specify 'USER 10001:10001'", dfPath)
		}
		if !strings.Contains(s, "--chown=10001:10001") {
			t.Errorf("expected %s to contain '--chown=10001:10001'", dfPath)
		}
		if strings.Contains(s, "USER root") || strings.Contains(s, "USER 0") {
			t.Errorf("%s must not switch to root in final stage", dfPath)
		}
	}

	// 2. Verify all compose files enforce rootless security directives
	composeFiles := []string{"../docker-compose.yml", "../docker-compose.prod.yml", "../docker-compose.os-test.yml"}
	requiredComposeMarkers := []string{
		"10001:10001",
		"userns_mode: \"keep-id\"",
		"no-new-privileges:true",
		"cap_drop:",
		"ALL",
	}
	for _, cfPath := range composeFiles {
		content, err := os.ReadFile(cfPath)
		if err != nil {
			t.Fatalf("failed to read %s: %v", cfPath, err)
		}
		s := string(content)
		for _, marker := range requiredComposeMarkers {
			if !strings.Contains(s, marker) {
				t.Errorf("expected %s to contain security marker %q", cfPath, marker)
			}
		}
	}

	// 3. Verify configuration files declare sandbox isolation block with UID 10001
	configFiles := []string{"../config.yaml", "../configs/ubuntu-tasks.yaml", "../configs/redhat-tasks.yaml", "../configs/cis-benchmarks-audit.yaml"}
	requiredConfigMarkers := []string{
		"sandbox:",
		"enforce_non_root: true",
		"uid: 10001",
		"gid: 10001",
		"keep-id",
	}
	for _, cfgPath := range configFiles {
		content, err := os.ReadFile(cfgPath)
		if err != nil {
			t.Fatalf("failed to read %s: %v", cfgPath, err)
		}
		s := string(content)
		for _, marker := range requiredConfigMarkers {
			if !strings.Contains(s, marker) {
				t.Errorf("expected %s to contain sandbox marker %q", cfgPath, marker)
			}
		}
	}
}

func TestConfigVersionDeclarationsAndAPIDocumentation(t *testing.T) {
	// 1. Verify config.yaml, configs/ubuntu-tasks.yaml, configs/redhat-tasks.yaml, and configs/cis-benchmarks-audit.yaml declare version: "2.2.0"
	configFiles := []string{"../config.yaml", "../configs/ubuntu-tasks.yaml", "../configs/redhat-tasks.yaml", "../configs/cis-benchmarks-audit.yaml"}
	for _, cfgPath := range configFiles {
		content, err := os.ReadFile(cfgPath)
		if err != nil {
			t.Fatalf("failed to read %s: %v", cfgPath, err)
		}
		if !strings.Contains(string(content), `version: "2.2.0"`) {
			t.Errorf("expected %s to declare version: \"2.2.0\"", cfgPath)
		}
	}

	// 2. Verify config.yaml declares multi_config version_path: "/api/v1/config/version"
	rootCfgBytes, err := os.ReadFile("../config.yaml")
	if err != nil {
		t.Fatalf("failed to read ../config.yaml: %v", err)
	}
	if !strings.Contains(string(rootCfgBytes), `version_path: "/api/v1/config/version"`) {
		t.Errorf(`expected ../config.yaml to declare version_path: "/api/v1/config/version"`)
	}

	// 3. Verify README.md and PROJECT.md document the version and config version endpoints
	readmeBytes, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatalf("failed to read ../README.md: %v", err)
	}
	readme := string(readmeBytes)
	for _, marker := range []string{"/api/v1/version", "/api/v1/config", "/api/v1/config/version"} {
		if !strings.Contains(readme, marker) {
			t.Errorf("expected ../README.md to document %q", marker)
		}
	}

	projectBytes, err := os.ReadFile("../PROJECT.md")
	if err != nil {
		t.Fatalf("failed to read ../PROJECT.md: %v", err)
	}
	project := string(projectBytes)
	for _, marker := range []string{"config_version", "config_version_path", "config_file", "/api/v1/config/version", "/api/v1/configs/{profile}/version"} {
		if !strings.Contains(project, marker) {
			t.Errorf("expected ../PROJECT.md to document %q", marker)
		}
	}
}

func TestMkDocsDiataxisToolchainAndWorkflowSecurity(t *testing.T) {
	// 1. Verify Docs-as-Code toolchain configuration files exist and include required settings.
	toolchainChecks := []struct {
		path    string
		markers []string
	}{
		{
			path: "../mkdocs.yml",
			markers: []string{
				"site_name: API Executor Documentation",
				"site_url: https://api-executor.lightpath.fr/",
				"repo_name: jmrenouard/api_executor",
				"scripts/mkdocs_hooks.py",
				"provider: mike",
			},
		},
		{
			path: "../.vale.ini",
			markers: []string{
				"StylesPath = .vale/styles",
				"[docs/02-how-to-guides/**/*.md]",
				"MinAlertLevel = error",
			},
		},
		{
			path: "../.markdownlint.json",
			markers: []string{
				`"MD013"`,
				`"MD024"`,
				`"MD046"`,
			},
		},
		{
			path: "../requirements-docs.txt",
			markers: []string{
				"mkdocs>=",
				"mkdocs-material>=",
				"pymdown-extensions>=",
			},
		},
	}

	for _, tc := range toolchainChecks {
		raw, err := os.ReadFile(tc.path)
		if err != nil {
			t.Fatalf("failed to read %s: %v", tc.path, err)
		}
		text := string(raw)
		for _, marker := range tc.markers {
			if !strings.Contains(text, marker) {
				t.Errorf("expected %s to contain %q", tc.path, marker)
			}
		}
	}

	// 2. Verify Diataxis portal and all four quadrant index pages exist.
	portalBytes, err := os.ReadFile("index.md")
	if err != nil {
		t.Fatalf("failed to read index.md: %v", err)
	}
	portal := string(portalBytes)
	for _, marker := range []string{
		"https://api-executor.lightpath.fr",
		"01-tutorials/index.md",
		"02-how-to-guides/index.md",
		"03-reference/index.md",
		"04-explanation/index.md",
	} {
		if !strings.Contains(portal, marker) {
			t.Errorf("expected docs/index.md to contain %q", marker)
		}
	}

	for _, quadrantIndex := range []string{
		"01-tutorials/index.md",
		"02-how-to-guides/index.md",
		"03-reference/index.md",
		"04-explanation/index.md",
	} {
		if _, err := os.Stat(quadrantIndex); err != nil {
			t.Errorf("expected Diataxis quadrant index %s to exist: %v", quadrantIndex, err)
		}
	}

	// 3. Verify GitHub Actions documentation workflows enforce least privilege, SHA pinning, and no script injection.
	usesRE := regexp.MustCompile(`^\s*(?:-\s+)?uses:\s*([^\s#]+)`)
	sha40RE := regexp.MustCompile(`^[0-9a-fA-F]{40}$`)
	runLineRE := regexp.MustCompile(`^\s*(?:-\s+)?run:\s*(.*)$`)

	workflowPaths := []string{
		"../.github/workflows/docs-ci.yml",
		"../.github/workflows/docs-publish.yml",
	}
	for _, wfPath := range workflowPaths {
		raw, err := os.ReadFile(wfPath)
		if err != nil {
			t.Fatalf("failed to read %s: %v", wfPath, err)
		}
		wf := strings.ReplaceAll(string(raw), "\r\n", "\n")

		if !strings.Contains(wf, "permissions:\n  contents: read") {
			t.Errorf("expected %s to declare top-level 'permissions:\\n  contents: read'", wfPath)
		}

		inRunBlock := false
		runKeyIndent := 0
		lines := strings.Split(wf, "\n")
		for idx, line := range lines {
			if inRunBlock {
				if strings.TrimSpace(line) == "" {
					continue
				}
				indent := len(line) - len(strings.TrimLeft(line, " "))
				if indent > runKeyIndent {
					if strings.Contains(line, "${{") {
						t.Errorf("%s:%d must not embed '${{' inside run: block", wfPath, idx+1)
					}
					continue
				}
				inRunBlock = false
			}

			if match := usesRE.FindStringSubmatch(line); match != nil {
				parts := strings.SplitN(match[1], "@", 2)
				if len(parts) != 2 || !sha40RE.MatchString(parts[1]) {
					t.Errorf("%s:%d uses unpinned or non-SHA action %q", wfPath, idx+1, match[1])
				}
			}

			if match := runLineRE.FindStringSubmatch(line); match != nil {
				val := strings.TrimSpace(match[1])
				if val == "|" || val == "|-" || val == "|+" || val == ">" || val == ">-" || val == ">+" {
					inRunBlock = true
					runKeyIndent = strings.Index(line, "run:")
				} else if strings.Contains(val, "${{") {
					t.Errorf("%s:%d must not embed '${{' inside inline run: command", wfPath, idx+1)
				}
			}
		}
	}

	publishRaw, err := os.ReadFile("../.github/workflows/docs-publish.yml")
	if err != nil {
		t.Fatalf("failed to read ../.github/workflows/docs-publish.yml: %v", err)
	}
	publishWF := string(publishRaw)
	for _, marker := range []string{"IONOS_REMOTE_PATH", "https://api-executor.lightpath.fr"} {
		if !strings.Contains(publishWF, marker) {
			t.Errorf("expected docs-publish.yml to contain %q", marker)
		}
	}
}

func TestDockerHubOverviewCompletenessAndLimits(t *testing.T) {
	overviewBytes, err := os.ReadFile("../docker/DOCKERHUB_OVERVIEW.md")
	if err != nil {
		t.Fatalf("failed to read ../docker/DOCKERHUB_OVERVIEW.md: %v", err)
	}
	if len(overviewBytes) <= 2000 || len(overviewBytes) > 25000 {
		t.Fatalf("expected DOCKERHUB_OVERVIEW.md size in (2000, 25000] bytes, got %d", len(overviewBytes))
	}

	overview := string(overviewBytes)
	for _, forbidden := range []string{"](docs/", "](../", "](./", "```mermaid"} {
		if strings.Contains(overview, forbidden) {
			t.Errorf("DOCKERHUB_OVERVIEW.md must not contain relative link or unsupported Mermaid block %q", forbidden)
		}
	}

	requiredMarkers := []string{
		"jmrenouard/api_executor",
		"10001:10001",
		"linux/amd64",
		"linux/arm64",
		"/health",
		"/readyz",
		"/api/v1/mcp",
		"/api/v1/jobs",
		"/api/v1/approvals",
		"cosign verify",
		"https://api-executor.lightpath.fr/",
	}
	for _, marker := range requiredMarkers {
		if !strings.Contains(overview, marker) {
			t.Errorf("expected DOCKERHUB_OVERVIEW.md to contain %q", marker)
		}
	}

	wfBytes, err := os.ReadFile("../.github/workflows/docker-publish.yml")
	if err != nil {
		t.Fatalf("failed to read ../.github/workflows/docker-publish.yml: %v", err)
	}
	wf := string(wfBytes)
	for _, marker := range []string{"docker-hub-overview:", "overview_only", "docker/DOCKERHUB_OVERVIEW.md"} {
		if !strings.Contains(wf, marker) {
			t.Errorf("expected docker-publish.yml to contain %q", marker)
		}
	}
}
