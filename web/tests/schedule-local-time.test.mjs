import test from 'node:test';
import assert from 'node:assert/strict';
import { toLocalInput, fromLocalInput } from '../src/feature/schedules/localTime.ts';

process.env.TZ = 'UTC';

test('schedule edit preserves seconds on both date limits', () => {
  for (const iso of ['2026-12-01T09:00:30.000Z', '2026-12-01T10:01:49.000Z']) {
    assert.equal(fromLocalInput(toLocalInput(iso)), iso);
  }
});

test('whole-minute limit round-trips', () => {
  const iso = '2026-12-01T09:00:00.000Z';
  assert.equal(fromLocalInput(toLocalInput(iso)), iso);
});

test('empty and invalid limits are omitted', () => {
  assert.equal(toLocalInput(), '');
  assert.equal(toLocalInput('invalid'), '');
  assert.equal(fromLocalInput(''), undefined);
  assert.equal(fromLocalInput('invalid'), undefined);
});
