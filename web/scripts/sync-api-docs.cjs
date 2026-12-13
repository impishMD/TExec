const { copyFileSync } = require('node:fs');
const { join } = require('node:path');
const { getAbsoluteFSPath } = require('swagger-ui-dist');

const source = getAbsoluteFSPath();
const target = join(__dirname, '../public/swagger');
const files = [
  'LICENSE', 'NOTICE', 'oauth2-redirect.html', 'oauth2-redirect.js',
  'swagger-ui.css', 'swagger-ui.css.map',
  'swagger-ui-bundle.js', 'swagger-ui-bundle.js.map', 'swagger-ui-bundle.js.LICENSE.txt',
  'swagger-ui-standalone-preset.js', 'swagger-ui-standalone-preset.js.map',
  'swagger-ui-standalone-preset.js.LICENSE.txt',
];
for (const file of files) {
  copyFileSync(join(source, file), join(target, file));
}
copyFileSync(join(__dirname, '../../api-docs.yml'), join(target, 'api-docs.yml'));
