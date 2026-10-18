"use client";
import { useEffect, useState } from 'react';
import { getPublicSite } from '@/lib/site-context';

export function SubdomainBenefit() {
  const [domain, setDomain] = useState('');
  useEffect(() => { setDomain(getPublicSite()?.tenant_base_domain ?? ''); }, []);
  if (!domain) return null;
  return <p className="mkt-caption">نشانی اختصاصی کسب‌وکارت هم رایگان است: <bdi dir="ltr">username.{domain}</bdi></p>;
}
