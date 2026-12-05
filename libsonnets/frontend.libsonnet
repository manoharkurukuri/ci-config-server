{
  Pipeline(cfg)::
    local nodeStep(name, commands) = {
      name: name,
      image: 'node:' + cfg.nodeVersion + '-bookworm',
      commands: commands,
    };
    local publish = [{ event: ['push', 'manual'], branch: 'main' }];
    local tag = '${CI_PIPELINE_NUMBER}-${CI_COMMIT_SHA:0:7}';
    {
      when: [
        { event: ['push', 'pull_request'], branch: 'main' },
        { event: 'manual' },
      ],
      steps: [
        nodeStep('install-dependencies', ['npm ci']),
        nodeStep('code-quality', ['npm run lint', 'npm audit --audit-level=high']),
        nodeStep('unit-test', ['npm test']),
        nodeStep('build-frontend', ['npm run build']),
      ] + (if cfg.publish then [
        {
          name: 'docker-build-and-push',
          image: 'docker.io/woodpeckerci/plugin-docker-buildx:6.1.2',
          settings: {
            repo: cfg.imageRepo,
            context: '.',
            dockerfile: './Dockerfile',
            platforms: cfg.platforms,
            tags: [tag],
            username: { from_secret: 'dockerhub_username' },
            password: { from_secret: 'dockerhub_token' },
          },
          when: publish,
        },
        {
          name: 'update-helm-image-tag',
          image: 'alpine:3.22',
          environment: {
            GITOPS_TOKEN: { from_secret: 'gitops_token' },
            GITOPS_REPOSITORY: cfg.helmRepo,
            IMAGE_TAG: tag,
          },
          commands: ['apk add --no-cache git yq curl ca-certificates tar', 'sh .ci/update-helm.sh'],
          when: publish,
        },
      ] else []),
    },
}
