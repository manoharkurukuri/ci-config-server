local ci = import 'frontend.libsonnet';
ci.Pipeline({
  nodeVersion: '24',
  imageRepo: 'mkurukuri/notes-frontend',
  platforms: 'linux/amd64,linux/arm64',
  helmRepo: 'manoharkurukuri/drone-devops-helm',
  // Start with false: only install, lint, audit, test, build.
  // Change to true after HTTPS, secrets and Helm path are verified.
  publish: false,
})
