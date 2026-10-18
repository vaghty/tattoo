"use client";
import { useEffect, useState } from 'react';
import { platformURL } from '@/lib/site-context';
import { AppShell } from './app-shell';
import { CustomerNav } from './customer-nav';
export function CustomerShell({title,children}:{title:string;children:React.ReactNode}){
 const [origin,setOrigin]=useState('');
 useEffect(()=>setOrigin(platformURL('')),[]);
 return <AppShell title={title} customer homeHref={origin+'/discover/'} navigation={<CustomerNav origin={origin}/>}>{children}</AppShell>
}
