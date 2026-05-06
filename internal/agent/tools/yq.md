Query and manipulate YAML, TOML, XML, and JSON files using yq expressions. Covers docker-compose.yml, CI/CD configs, k8s manifests, Cargo.toml, pyproject.toml, and any structured config format.

Requires `yq` (mikefarah/yq) to be installed on the system. Detects format by file extension.

**Parameters:**
- `input_file` (optional): Path to a structured data file. Supports .yaml, .yml, .toml, .xml, .json extensions.
- `expression` (optional): yq filter expression. Defaults to `.` (entire file).
- `output_format` (optional): Output format override: yaml, json, toml, xml. Defaults to input format.

**Examples:**
- K8s image: `input_file: "deployment.yaml", expression: ".spec.template.spec.containers[0].image"`
- CI steps: `input_file: ".github/workflows/ci.yml", expression: ".jobs.build.steps[].name"`
- TOML version: `input_file: "Cargo.toml", expression: ".package.version"`

**When to use:**
- Reading YAML/TOML/XML configuration files
- Querying CI/CD pipelines, docker-compose, k8s manifests
- Extracting fields from Cargo.toml, pyproject.toml
- Converting between structured data formats
