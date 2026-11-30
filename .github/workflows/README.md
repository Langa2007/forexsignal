
# GitHub Actions

## CI

The CI workflow runs on pushes and pull requests.

It checks:

- Go formatting, tests, and build
- Vue frontend dependencies and production build
- Frontend port 3000 configuration
- Python syntax
- Docker image builds

## Releases

Push a version tag to publish a GitHub Release.

Example:

```bash
git tag v0.1.0
git push origin v0.1.0
```

The release contains:

- Source archive
- SHA256 checksum
- Automatically generated release notes
