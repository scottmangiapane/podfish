// https://docs.expo.dev/guides/using-eslint/
const { defineConfig } = require('eslint/config');
const expoConfig = require('eslint-config-expo/flat');

const audio = { name: 'expo-audio', message: 'Use src/player instead, so that the player can be replaced in one place.' };
const request = { name: '@/api/request', message: 'Add a function or hook to src/api instead.' };

module.exports = defineConfig([
  expoConfig,
  {
    ignores: ['dist/*'],
  },
  {
    files: ['src/**'],
    ignores: ['src/player/**', 'src/testing/**'],
    rules: { 'no-restricted-imports': ['error', audio] },
  },
  {
    files: ['src/app/**', 'src/components/**'],
    rules: { 'no-restricted-imports': ['error', audio, request] },
  },
]);
