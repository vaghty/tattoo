import test from 'node:test';
import assert from 'node:assert/strict';
import {receiptStep,needsReview,displayTotal} from '../components/booking/receipt-state.ts';

const quote={policy_version:'schedule-v1',business_id:'shop',workspace_version:2,
 date:'2026-12-19',start:'10:00',duration_minutes:30,total_rial:'0',
 services:[{id:'one',price_rial:'',duration_minutes:30}]};
test('scheduling outcomes do not authorize any legacy payment prompt',()=>{
 for(const status of ['held','pending','confirmed','cancelled','in_progress','completed']){
  for(const payment_mode of ['mock','wallet','none'])assert.equal(receiptStep({quote,status,payment_mode}),5);
 }
 assert.equal(receiptStep({quote:{policy_version:'free-wallet-v1'},status:'held',payment_mode:'wallet'}),4);
});
test('review compares the agreed slot, business and service terms independently of token rotation',()=>{
 assert.equal(needsReview(quote,{...quote,token:'fresh',customer_binding:'new'}),false);
 for(const change of [{start:'11:00'},{workspace_version:3},{services:[]},{policy_version:'free-wallet-v1'},
  {approval_required:true},{duration_minutes:45},{services:[{...quote.services[0],price_rial:'0'}]}]){
  assert.equal(needsReview(quote,{...quote,...change}),true);
 }
 assert.equal(displayTotal(quote),'');
 assert.equal(displayTotal({...quote,services:[{price_rial:'0'}]}),'0');
});
