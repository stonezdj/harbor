const fs = require('fs');
const { spawnSync } = require('child_process');

const nodeArgs = ['--max_old_space_size=2048'];
if (parseInt(process.versions.openssl, 10) >= 3) {
  nodeArgs.push('--openssl-legacy-provider');
}

const args = ['./node_modules/@angular/cli/bin/ng', 'serve', '--ssl', 'true', '--host', '0.0.0.0'];
if (fs.existsSync('proxy.config.mjs')) {
  args.push('--proxy-config', 'proxy.config.mjs');
} else if (fs.existsSync('proxy.config.json')) {
  args.push('--proxy-config', 'proxy.config.json');
} else {
  console.warn('No proxy configuration found; backend requests will not be proxied. See README.md.');
  args.push('--proxy-config', 'scripts/empty-proxy.json');
}

const result = spawnSync(process.execPath, nodeArgs.concat(args, process.argv.slice(2)), { stdio: 'inherit' });
if (result.error) {
  console.error(result.error);
}
process.exit(result.status === null ? 1 : result.status);
