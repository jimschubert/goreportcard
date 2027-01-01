# Container Images

Each [release](https://github.com/jimschubert/goreportcard/releases) publishes three images to Docker Hub and mirrors them to GitHub Container Registry (`ghcr.io/jimschubert/`):

| Image | Purpose |
| --- | --- |
| `jimschubert/goreportcard` | Self-hosted web app |
| `jimschubert/goreportcard-cli` | CLI for grading a local Go repo |
| `jimschubert/goreportcard-action` | Runtime image behind the `jimschubert/goreportcard` GitHub Action |

Full release tags (`v0.3.0`, `v1.2.3`, etc.) are immutable. Moving tags are also updated on each release: `latest`, major (`v0`, `v1`), and minor (`v0.3`, `v1.0`). The examples below use `latest`, or `v0` for the GitHub Action, so pin a specific version tag if you need reproducible runs.

## Web app

Run the web UI on [http://localhost:8000](http://localhost:8000):

```sh
docker run --rm -p 8000:8000 jimschubert/goreportcard:latest
```

The container stores cached reports in Badger at `/data` (`GRC_DATABASE_PATH=/data`). Mount a volume there if you want cached results to survive container restarts:

```sh
docker run --rm -p 8000:8000 \
  -v goreportcard-data:/data \
  jimschubert/goreportcard:latest
```

## CLI

Mount the current working directory at `/src`

```sh
docker run --rm -v "$PWD:/src" jimschubert/goreportcard-cli:latest
```

Any arguments after the image name are passed straight to `goreportcard-cli`:

```sh
docker run --rm -v "$PWD:/src" jimschubert/goreportcard-cli:latest \
  -v -t 80 -no-error
```

CLI flags:

- `-v`: print per-file details for failing checks.
- `-j`: print results as JSON.
- `-d`: directory to grade (defaults to `.`, which is `/src` in the container).
- `-t`: minimum passing score as a percentage (`0` to `100`).
- `-no-error`: exit `0` even if a check fails to run or the score falls below `-t`.

## GitHub Action

You normally don't run `jimschubert/goreportcard-action` directly. Reference the repository in your workflow instead, and GitHub Actions will pull the matching container image defined in `action.yml`:

```yaml
- uses: actions/checkout@v7
- uses: jimschubert/goreportcard@v0
  with:
    dir: .
    threshold: '80'
    no_error: 'false'
    badge_file: 'badge.json'
    markdown_file: 'report.md'
```

The action always writes a Markdown report to the job's step summary. Setting `markdown_file` also saves a copy to disk inside `dir` which you can later upload as an artifact or store elsewhere.

### Inputs

| Input | Default | Description |
| --- | --- | --- |
| `dir` | `.` | Directory to grade, relative to the repository root |
| `threshold` | `0` | Minimum passing percentage (`0`-`100`) |
| `no_error` | `false` | Keep the step green (emitting warnings instead) when checks error or the score is below `threshold` |
| `badge_file` | `badge.json` | Where to write the Shields.io endpoint JSON, relative to `dir` |
| `markdown_file` | `""` | Optional path to write the Markdown report, relative to `dir` |

### Outputs

| Output | Description |
| --- | --- |
| `badge` | Workspace-relative path to the generated badge JSON file |
| `markdown` | Workspace-relative path to the Markdown report file (when `markdown_file` is set) |
| `message` | Badge text, such as `A+` or `error` |
| `color` | Badge color, such as `brightgreen`, `green`, or `lightgrey` |

### Publishing a badge

This action generates the [Shields.io endpoint](https://shields.io/badges/endpoint-badge) JSON during your workflow run, but it doesn't host that file anywhere. To show a badge in your README, you need to put the JSON somewhere Shields.io can fetch over HTTPS.

If you already deploy to GitHub Pages (or another static host), the simplest option is to copy `badge.json` into your published site artifacts and point Shields.io at that URL:

```markdown
![Go Report Card](https://img.shields.io/endpoint?url=https://<owner>.github.io/<repo>/badge.json)
```

If you don't want to host `badge.json` yourself, a couple of third-party actions can publish a badge from the `message` and `color` outputs instead. Note that these aren't maintained by or affiliated with this project, so check their required permissions and pin versions/SHAs according to your own security setup.

#### Option 1: Gist via Dynamic Badges

[Dynamic Badges](https://github.com/marketplace/actions/dynamic-badges) writes endpoint JSON to a GitHub Gist. Create a gist, store a personal access token with `gist` scope in `GIST_SECRET`, and pass your gist ID:

```yaml
- name: Grade Go project
  id: report
  uses: jimschubert/goreportcard@v0

- uses: schneegans/dynamic-badges-action@v1.9.0
  with:
    auth: ${{ secrets.GIST_SECRET }}
    gistID: <gist-id>
    filename: go-report-card.json
    label: go report
    message: ${{ steps.report.outputs.message }}
    color: ${{ steps.report.outputs.color }}
```

```markdown
![Go Report Card](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/<owner>/<gist-id>/raw/go-report-card.json)
```

#### Option 2: Repository wiki via Build-A-Badge

[Build-A-Badge](https://github.com/marketplace/actions/build-a-badge) stores the badge payload in your repository's wiki (the wiki must already exist with at least one page, and the job needs `contents: write`):

```yaml
- name: Grade Go project
  id: report
  uses: jimschubert/goreportcard@v0

- uses: peterrhodesdev/build-a-badge@v1.3.1
  with:
    token: ${{ secrets.GITHUB_TOKEN }}
    filename: go-report-card
    label: go report
    message: ${{ steps.report.outputs.message }}
    color: ${{ steps.report.outputs.color }}
```

```markdown
![Go Report Card](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/wiki/<owner>/<repo>/go-report-card.md)
```
