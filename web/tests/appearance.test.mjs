import { test } from 'node:test';
import assert from 'node:assert/strict';
import vm from 'node:vm';
import { appearanceBootstrap, appearanceValue, resolvedTheme } from '../lib/appearance.ts';

test('only valid client appearance values are accepted',()=>{
  for(const value of [null,undefined,'',false,'DARK','<script>','unexpected'])assert.equal(appearanceValue(value),'system');
  assert.equal(appearanceValue('dark'),'dark');assert.equal(appearanceValue('light'),'light');
  assert.equal(resolvedTheme('system',true),'dark');assert.equal(resolvedTheme('light',true),'light');
});
test('the prepaint bootstrap honors storage, system appearance and blocked storage',()=>{
  for(const [saved,dark,expected] of [['dark',false,'dark'],['light',true,'light'],[null,true,'dark'],['invalid',false,'light']]){
    const root={dataset:{}};
    vm.runInNewContext(appearanceBootstrap,{document:{documentElement:root},localStorage:{getItem:()=>saved},matchMedia:()=>({matches:dark})});
    assert.equal(root.dataset.theme,expected);
  }
  const root={dataset:{}};
  vm.runInNewContext(appearanceBootstrap,{document:{documentElement:root},localStorage:{getItem:()=>{throw new Error('blocked')}},matchMedia:()=>({matches:true})});
  assert.deepEqual(root.dataset,{appearance:'system',theme:'dark'});
});
