import assert from 'node:assert/strict';
import test from 'node:test';
import {
  mergeRecords,
  nextUp,
  parseRecords,
  statusOf,
  summarize,
  updateRecord,
  validRecord,
} from '../src/lib/progress.ts';

const guides = ['a', 'b', 'c', 'd'].map((id) => ({
  id,
  title: id,
  series: 's',
  summary: '',
  minutes: 3,
}));

test('validRecord accepts only well-formed records', () => {
  assert.equal(
    validRecord({ id: 'a-1', confirmed: true, passed: false }),
    true,
  );
  assert.equal(validRecord({ id: 'A', confirmed: true, passed: false }), false);
  assert.equal(validRecord({ id: 'a', confirmed: 1, passed: false }), false);
  assert.equal(validRecord(null), false);
});

test('parseRecords rejects damaged storage and accepts empty', () => {
  assert.deepEqual(parseRecords(null), []);
  assert.throws(() => parseRecords('{"id":"a"}'));
  assert.throws(() => parseRecords('[{"id":"a"}]'));
  assert.throws(() => parseRecords('not json'));
});

test('mergeRecords keeps one record per guide and never loses a flag', () => {
  const merged = mergeRecords(
    [{ id: 'a', confirmed: true, passed: false }],
    [
      { id: 'a', confirmed: false, passed: true },
      { id: 'b', confirmed: false, passed: false },
    ],
  );
  assert.equal(merged.length, 2);
  assert.deepEqual(
    merged.find((r) => r.id === 'a'),
    {
      id: 'a',
      confirmed: true,
      passed: true,
    },
  );
});

test('statusOf needs both flags for complete', () => {
  assert.equal(statusOf(undefined), 'not-started');
  assert.equal(
    statusOf({ id: 'a', confirmed: true, passed: false }),
    'in-progress',
  );
  assert.equal(
    statusOf({ id: 'a', confirmed: false, passed: true }),
    'in-progress',
  );
  assert.equal(
    statusOf({ id: 'a', confirmed: true, passed: true }),
    'complete',
  );
});

test('updateRecord changes one flag and keeps the other', () => {
  let records = updateRecord([], 'a', { passed: true });
  records = updateRecord(records, 'a', { confirmed: true });
  assert.deepEqual(records, [{ id: 'a', confirmed: true, passed: true }]);
});

test('summarize and nextUp skip complete guides and put started ones first', () => {
  const records = [
    { id: 'a', confirmed: true, passed: true },
    { id: 'c', confirmed: false, passed: true },
  ];
  const s = summarize(guides, records);
  assert.equal(s.complete.length, 1);
  assert.equal(s.inProgress.length, 1);
  assert.deepEqual(
    nextUp(guides, records, 2).map((g) => g.id),
    ['c', 'b'],
  );
  assert.deepEqual(
    nextUp(guides, [], 3).map((g) => g.id),
    ['a', 'b', 'c'],
  );
});
