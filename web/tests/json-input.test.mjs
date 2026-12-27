import test from 'node:test';
import assert from 'node:assert/strict';
import { jsonToText, parseJsonInput, parseTags, tagsToText } from '../src/lib/json.ts';

test('blank input omits the value while JSON null supplies one', () => {
  assert.deepEqual(parseJsonInput(''), { ok: true, value: undefined });
  assert.deepEqual(parseJsonInput(' \t\n '), { ok: true, value: undefined });
  assert.deepEqual(parseJsonInput(' null '), { ok: true, value: null });
});

test('falsy JSON values keep their types', () => {
  assert.deepEqual(parseJsonInput('false'), { ok: true, value: false });
  assert.deepEqual(parseJsonInput('0'), { ok: true, value: 0 });
  assert.deepEqual(parseJsonInput('""'), { ok: true, value: '' });
});

test('nested workflow input preserves objects and arrays', () => {
  const input = '{"order":{"id":"007","items":[0,false,null]}}';
  assert.deepEqual(parseJsonInput(input), {
    ok: true,
    value: { order: { id: '007', items: [0, false, null] } },
  });
});

test('malformed JSON returns an error instead of throwing', () => {
  const result = parseJsonInput('{"order":');
  assert.equal(result.ok, false);
  assert.match(result.error, /\S/);
});

test('schedule input keeps strings even when they look like JSON', () => {
  for (const value of ['123', 'true', 'hello', 'null', '', '{"id":1}', '["a","b"]']) {
    assert.deepEqual(parseJsonInput(jsonToText(value)), { ok: true, value });
  }
});

test('schedule input keeps JSON null distinct from no input', () => {
  assert.equal(jsonToText(undefined), '');
  assert.equal(jsonToText(null), 'null');
  for (const value of [undefined, null, false, 0, { id: '007' }, [0, false, null]]) {
    assert.deepEqual(parseJsonInput(jsonToText(value)), { ok: true, value });
  }
});

test('a comma and another equals sign stay in the same schedule tag', () => {
  const tags = { filter: 'a,b=c', team: 'billing' };
  assert.deepEqual(parseTags(tagsToText(tags)), { ok: true, value: tags });
});

test('a comma in a schedule tag does not require another key', () => {
  const tags = { filter: 'a,b' };
  assert.deepEqual(parseTags(tagsToText(tags)), { ok: true, value: tags });
});

test('tags use one key=value per line and ignore blank lines', () => {
  assert.deepEqual(parseTags(' team=billing\r\n\r\nregion=\n'), {
    ok: true,
    value: { team: 'billing', region: '' },
  });
  assert.deepEqual(parseTags(' \n'), { ok: true, value: undefined });
  assert.equal(parseTags('team=billing\nmissing-value').ok, false);
  assert.equal(parseTags('=missing-key').ok, false);
});
