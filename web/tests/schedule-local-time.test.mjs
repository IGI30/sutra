import test from 'node:test';
import assert from 'node:assert/strict';
import { toLocalInput, fromLocalInput } from '../src/feature/schedules/localTime.ts';

// The two occurrences of 01:30 on 2026-11-01 are different instants in this zone.
process.env.TZ = 'America/New_York';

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


test('unchanged local limits retain their own instant on either side of the clock change', () => {
  const first = '2026-11-01T05:30:00.000Z';
  const second = '2026-11-01T06:30:00.000Z';
  assert.equal(toLocalInput(first), toLocalInput(second));
  // Browsers may omit zero seconds from a datetime-local value.
  assert.equal(fromLocalInput('2026-11-01T01:30', first), first);
  assert.equal(fromLocalInput('2026-11-01T01:30', second), second);
  assert.equal(fromLocalInput(toLocalInput(second), second), second);
});

test('unchanged limits keep precision that the editor does not display', () => {
  const original = '2026-11-01T01:30:21.123456-05:00';
  assert.equal(fromLocalInput(toLocalInput(original), original), original);
});

test('new, changed and cleared limits do not reuse a saved instant', () => {
  const original = '2026-11-01T06:30:00.000Z';
  assert.equal(fromLocalInput('2026-11-01T01:40', original), '2026-11-01T05:40:00.000Z');
  assert.equal(fromLocalInput('2026-11-01T01:30'), '2026-11-01T05:30:00.000Z');
  assert.equal(fromLocalInput('', original), undefined);
});
