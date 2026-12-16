'use strict';

const fs = require('node:fs');
const path = require('node:path');

const OFF_VALUES = ['off', '0', 'false'];
const REMINDER =
  'This project has React Native in package.json. Before the first edit of app code, ' +
  'open the react-native-best-practices skill with the Skill tool and read the sub-skill that matches the task.';

main();

function main() {
  if (isTurnedOff()) {
    return;
  }
  const projectDir = process.env.CLAUDE_PROJECT_DIR || process.cwd();
  if (usesReactNative(projectDir)) {
    console.log(REMINDER);
  }
}

function isTurnedOff() {
  const setting = (process.env.SWM_SKILLS_HOOK || '').trim().toLowerCase();
  return OFF_VALUES.includes(setting);
}

function usesReactNative(projectDir) {
  const dependencies = readDependencies(path.join(projectDir, 'package.json'));
  return 'react-native' in dependencies;
}

function readDependencies(packageJsonPath) {
  try {
    const manifest = JSON.parse(fs.readFileSync(packageJsonPath, 'utf8'));
    return { ...manifest.dependencies, ...manifest.devDependencies };
  } catch {
    return {};
  }
}
