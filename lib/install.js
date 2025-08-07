#!/usr/bin/env node

const fs = require('fs');
const path = require('path');
const https = require('https');
const { execSync } = require('child_process');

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
let binaryName = `make-csr-${goPlatform}-${goArch}`;
if (platform === 'win32') {
  binaryName += '.exe';
}

const distDir = path.join(__dirname, '..', 'dist');
const binaryPath = path.join(distDir, binaryName);

// Check if binary already exists
if (fs.existsSync(binaryPath)) {
  console.log(`Binary already exists: ${binaryName}`);
  
  // Make sure it's executable on Unix-like systems
  if (platform !== 'win32') {
    try {
      fs.chmodSync(binaryPath, 0o755);
      console.log('Binary permissions set to executable.');
    } catch (err) {
      console.error(`Failed to set binary permissions: ${err.message}`);
    }
  }
  
  process.exit(0);
}

console.log(`Installing make-csr-cli for ${goPlatform}/${goArch}...`);

// For local development, the binaries should already be in dist/
// This install script is mainly for npm installations where binaries might need to be downloaded

// Create dist directory if it doesn't exist
if (!fs.existsSync(distDir)) {
  fs.mkdirSync(distDir, { recursive: true });
}

// Check if we're in development (binaries should be built)
const allBinaries = [
  'make-csr-darwin-amd64',
  'make-csr-darwin-arm64',
  'make-csr-linux-amd64',
  'make-csr-linux-arm64',
  'make-csr-windows-amd64.exe'
];

const existingBinaries = allBinaries.filter(bin => 
  fs.existsSync(path.join(distDir, bin))
);

if (existingBinaries.length === 0) {
  console.log('No pre-built binaries found. This might be a fresh npm install.');
  console.log('Please ensure the package was published with the dist/ directory.');
  
  // In a production npm package, you might want to download binaries from GitHub releases
  // For now, we'll just inform the user
  console.error('ERROR: Binary files are missing from the package.');
  console.error('This might indicate an issue with the npm package.');
  console.error('Please report this issue at: https://github.com/hst-bridge/make-csr-cli/issues');
  process.exit(1);
}

// Make sure the correct binary for this platform exists
if (!fs.existsSync(binaryPath)) {
  console.error(`Binary for your platform not found: ${binaryName}`);
  console.error('Available binaries:', existingBinaries.join(', '));
  process.exit(1);
}

// Make the binary executable on Unix-like systems
if (platform !== 'win32') {
  try {
    fs.chmodSync(binaryPath, 0o755);
    console.log(`Successfully installed ${binaryName}`);
  } catch (err) {
    console.error(`Failed to make binary executable: ${err.message}`);
    process.exit(1);
  }
} else {
  console.log(`Successfully installed ${binaryName}`);
}