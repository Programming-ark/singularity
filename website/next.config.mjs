import { fileURLToPath } from 'node:url';

const config = {
  output: 'export',
  trailingSlash: true,
  turbopack: { root: fileURLToPath(new URL('.', import.meta.url)) },
};

export default config;
