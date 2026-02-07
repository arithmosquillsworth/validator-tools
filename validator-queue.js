#!/usr/bin/env node
// Validator Queue Tracker - Actually works

const https = require('https');

async function fetchValidatorQueue() {
  return new Promise((resolve, reject) => {
    https.get('https://beaconcha.in/api/v1/validators/queue', (res) => {
      let data = '';
      res.on('data', chunk => data += chunk);
      res.on('end', () => {
        try {
          resolve(JSON.parse(data));
        } catch (e) {
          reject(e);
        }
      });
    }).on('error', reject);
  });
}

async function main() {
  console.log('Fetching validator queue...\n');
  
  try {
    const result = await fetchValidatorQueue();
    const data = result.data;
    
    console.log('=== Ethereum Validator Queue ===');
    console.log(`Entering:    ${data.beaconchain_entering.toLocaleString()} validators`);
    console.log(`Exiting:     ${data.beaconchain_exiting.toLocaleString()} validators`);
    console.log(`Est. Wait:   ~${Math.round(data.beaconchain_entering / 1800)} days`);
    console.log(`\nTimestamp: ${new Date().toISOString()}`);
    
    // Output JSON for piping
    if (process.argv.includes('--json')) {
      console.log(JSON.stringify({
        entering: data.beaconchain_entering,
        exiting: data.beaconchain_exiting,
        estWaitDays: Math.round(data.beaconchain_entering / 1800),
        timestamp: new Date().toISOString()
      }, null, 2));
    }
  } catch (err) {
    console.error('Failed:', err.message);
    process.exit(1);
  }
}

main();
