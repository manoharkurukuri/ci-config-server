{
  when: [{ event: ['push', 'manual'], branch: 'main' }],
  steps: [{
    name: 'hello-jsonnet',
    image: 'alpine:3.22',
    commands: ['echo "Jsonnet to YAML works!"', 'echo "Pipeline $CI_PIPELINE_NUMBER"', 'ls -la'],
  }],
}
