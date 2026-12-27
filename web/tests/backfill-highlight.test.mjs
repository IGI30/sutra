import test from 'node:test';
import assert from 'node:assert/strict';
import { scrollToBackfillOnce } from '../src/feature/schedules/backfill.ts';

const options = { block: 'center', behavior: 'smooth' };

test('a linked backfill scrolls once when its row arrives, not again on each poll', () => {
  const calls = [];
  const row = { scrollIntoView: opts => calls.push(opts) };
  let remembered;

  remembered = scrollToBackfillOnce('A', remembered, null);
  assert.equal(remembered, undefined);
  assert.deepEqual(calls, []);

  remembered = scrollToBackfillOnce('A', remembered, row);
  assert.equal(remembered, 'A');
  for (const refreshedRow of [row, { ...row }, null, row]) {
    remembered = scrollToBackfillOnce('A', remembered, refreshedRow);
    assert.equal(remembered, 'A');
  }
  assert.deepEqual(calls, [options]);
});

test('a new highlight scrolls once, even after a missing or cleared target', () => {
  const calls = [];
  const a = { scrollIntoView: opts => calls.push(['A', opts]) };
  const b = { scrollIntoView: opts => calls.push(['B', opts]) };
  let remembered = scrollToBackfillOnce('A', undefined, a);

  remembered = scrollToBackfillOnce('B', remembered, null);
  assert.equal(remembered, undefined);
  remembered = scrollToBackfillOnce('A', remembered, a);
  remembered = scrollToBackfillOnce('B', remembered, b);
  remembered = scrollToBackfillOnce('B', remembered, b);
  assert.equal(remembered, 'B');

  remembered = scrollToBackfillOnce(undefined, remembered, null);
  assert.equal(remembered, undefined);
  remembered = scrollToBackfillOnce('B', remembered, b);
  assert.equal(remembered, 'B');
  assert.deepEqual(calls, [['A', options], ['A', options], ['B', options], ['B', options]]);
});
