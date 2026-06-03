#!/usr/bin/env node

const { spawn } = require('child_process');
const path = require('path');
const fs = require('fs');

// Determine the platform and architecture
const platform = process.platform;
const arch = process.arch === 'x64' ? 'amd64' : process.arch;

// Map Node.js platform names to Go platform names
const platformMap = {
  'darwin': 'darwin',
  'linux': 'linux',
  'win32': 'windows'
};

const goPlatform = platformMap[platform];
const goArch = arch;

if (!goPlatform) {
  console.error(`Unsupported platform: ${platform}`);
  process.exit(1);
}

// Construct the binary name
let binaryName = `certpilot-${goPlatform}-${goArch}`;
if (platform === 'win32') {
  binaryName += '.exe';
}

// Get the binary path
const binaryPath = path.join(__dirname, '..', 'dist', binaryName);

// Check if binary exists
if (!fs.existsSync(binaryPath)) {
  console.error(`Binary not found: ${binaryPath}`);
  console.error('Please run "npm run postinstall" to download the correct binary for your platform.');
  process.exit(1);
}

// Make sure the binary is executable (Unix-like systems)
if (platform !== 'win32') {
  try {
    fs.chmodSync(binaryPath, 0o755);
  } catch (err) {
    console.error(`Failed to make binary executable: ${err.message}`);
  }
}

// Run the binary with the provided arguments
const child = spawn(binaryPath, process.argv.slice(2), {
  stdio: 'inherit',
  shell: false
});

child.on('error', (err) => {
  console.error(`Failed to run certpilot: ${err.message}`);
  process.exit(1);
});

child.on('exit', (code) => {
  process.exit(code || 0);
});
