import assert from 'node:assert/strict';
import { test } from 'node:test';
import { createRequire } from 'node:module';
import { readFileSync } from 'node:fs';
import ts from 'typescript';

const require = createRequire(import.meta.url);
require.extensions['.ts'] = (module, filename) => {
  const { outputText } = ts.transpileModule(readFileSync(filename, 'utf8'), { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 }, fileName: filename });
  module._compile(outputText, filename);
};
const { PROVIDERS, getDefaultBaseURL, getDefaultModel, getModelContextWindow, newProfile } = require('../src/components/settings/ai/types.ts');

test('AI/ML API 作为普通 OpenAI 兼容 Provider 出现在列表中', () => {
  const entry = PROVIDERS.find(p => p.value === 'aimlapi');
  assert.ok(entry);
  assert.equal(entry.label, 'AI/ML API');
  assert.equal(getDefaultBaseURL('aimlapi'), 'https://api.aimlapi.com/v1');
  assert.equal(getDefaultModel('aimlapi'), 'deepseek/deepseek-v4-pro');
  assert.equal(getModelContextWindow('aimlapi'), 1000000);
  assert.equal(new URL(entry.keyUrl).hostname, 'aimlapi.com');
  // 只新增列表项，新建配置的默认 Provider 不变。
  assert.equal(newProfile(1).provider, 'deepseek');
  assert.equal(PROVIDERS[0].value, 'deepseek');
});
