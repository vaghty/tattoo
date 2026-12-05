"use client";
import { lazy, Suspense, useEffect, useState } from 'react';
import { getPublicSite } from '@/lib/site-context';
import { AppShell } from './app-shell';
import { CustomerNav } from './customer-nav';

const CustomerMenu = lazy(() => import('./customer-menu').then(m => ({ default: m.CustomerMenu })));
const menuPlaceholder = <span className="customer-menu-placeholder" aria-hidden="true"/>;

export function CustomerShell({title,children,headerActions}:{title:string;children:React.ReactNode;headerActions?:React.ReactNode}){
 const [origin,setOrigin]=useState<string | null>(null);
 useEffect(() => {
  const site = getPublicSite();
  // Relative links retain Next's transition feedback on the apex; a tenant
  // always links back to the server-attested platform origin instead.
  setOrigin(site?.tenant ? site.apex_origin : '');
 }, []);
 const home = origin ?? '';
 return <AppShell title={title} customer homeHref={home+'/discover/'} navigation={<CustomerNav origin={home}/>}
  headerActions={!origin ? <>{headerActions}{origin === null ? menuPlaceholder :
    <Suspense fallback={menuPlaceholder}><CustomerMenu/></Suspense>}</> : null}>{children}</AppShell>
}
