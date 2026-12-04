"use client";
import { useEffect, useState } from 'react';
import { getPublicSite } from '@/lib/site-context';
import { AppShell } from './app-shell';
import { CustomerNav } from './customer-nav';
export function CustomerShell({title,children,headerActions}:{title:string;children:React.ReactNode;headerActions?:React.ReactNode}){
 const [origin,setOrigin]=useState('');
 useEffect(() => {
  const site = getPublicSite();
  // Relative links retain Next's transition feedback on the apex; a tenant
  // always links back to the server-attested platform origin instead.
  if (site?.tenant) setOrigin(site.apex_origin);
 }, []);
 return <AppShell title={title} customer homeHref={origin+'/discover/'} navigation={<CustomerNav origin={origin}/>}
  headerActions={!origin ? headerActions : null}>{children}</AppShell>
}
