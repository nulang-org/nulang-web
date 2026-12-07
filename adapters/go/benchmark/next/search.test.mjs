import {test} from 'node:test';
import assert from 'node:assert/strict';
import {search} from './search.mjs';
test('shared fixture semantics',()=>{assert.deepEqual(search(' THINKPAD '),[{Title:'ThinkPad T14 (synthetic)',Price:250000}]);assert.equal(search('missing').length,0);assert.throws(()=>search('x'.repeat(101)));});
