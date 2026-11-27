# Photo

Demo service for the Octopus Deploy Fundamentals training.

- `cmd/server`: a small Go web server that shows its environment, site, version and pod
- `deployments/helm/photo`: the Helm chart Octopus deploys through the Kubernetes agent
- `.github/workflows/build-and-release.yml`: builds the image and chart, publishes them to GitHub Container Registry, pushes build information and creates the release in Octopus

Run the workflow from the Actions tab with a version such as `1.0.0`, or push a `v1.0.0` tag.

The `baseline` tag marks the state before the demo. The demo adds `.octopus/photo` when Photo is moved to version control; resetting the demo returns `main` to `baseline`.
