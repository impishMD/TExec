const { spawn } = require('node:child_process');

// Mocha under Vue CLI can exit with code 0 after printing failed tests.
// Check the summary as well as the child process exit code.
const runner = spawn(process.execPath, [
  require.resolve('@vue/cli-service/bin/vue-cli-service.js'),
  'test:unit', '--include', 'tests/unit/setup.js', ...process.argv.slice(2),
], {
  stdio: ['inherit', 'pipe', 'inherit'],
  env: {
    ...process.env,
    NODE_OPTIONS: [process.env.NODE_OPTIONS, '--no-experimental-webstorage'].filter(Boolean).join(' '),
  },
});
let summary = '';
runner.stdout.on('data', (data) => {
  process.stdout.write(data);
  summary = (summary + data).slice(-65536);
});
runner.on('close', (code) => {
  const plain = require('node:util').stripVTControlCharacters(summary);
  const failed = /\b[1-9]\d* failing\b/.test(plain);
  process.exitCode = code === 0 && !failed && /\b[1-9]\d* passing\b/.test(plain) ? 0 : 1;
});
