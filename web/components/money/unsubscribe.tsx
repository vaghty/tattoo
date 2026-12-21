"use client";
import { useEffect, useRef, useState } from 'react';
import { createClient, RequestError } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import './money.css';

type State = 'loading' | 'invalid' | 'ready' | 'sending' | 'retry' | 'done';

export function Unsubscribe() {
  const [api] = useState(createClient);
  const [state, setState] = useState<State>('loading');
  const token = useRef('');
  const sending = useRef(false);

  useEffect(() => {
    const values = new URLSearchParams(location.search).getAll('token');
    if (location.search || location.hash) {
      // Keep the capability in this tab's mounted confirmation only.
      history.replaceState(null, '', location.pathname);
      token.current = values.length === 1 && /^un_[0-9A-HJKMNP-TV-Z]{26}$/.test(values[0]) ? values[0] : '';
    }
    setState(token.current ? 'ready' : 'invalid');
    return () => api.dispose();
  }, [api]);

  async function confirm() {
    if (!token.current || sending.current) return;
    sending.current = true;
    setState('sending');
    try {
      const result = await api.request<{unsubscribed:boolean}>('/v1/public/sms/unsubscribe', {
        method: 'POST', body: {token: token.current},
      });
      if (result?.unsubscribed !== true) {
        setState('retry');
        return;
      }
      token.current = '';
      setState('done');
    } catch (error) {
      if (error instanceof RequestError && [400, 404, 410].includes(error.status)) {
        token.current = '';
        setState('invalid');
      } else {
        setState('retry');
      }
    } finally {
      sending.current = false;
    }
  }

  return <main id="main" className="money-page">
    <section className="money-card money-payment">
      <img src="/logo.svg" width={40} height={40} alt="وقتی"/>
      <h1>لغو دریافت پیامک</h1>
      {state === 'invalid' ? <>
        <p role="alert">این لینک معتبر نیست. لینک لغو دریافت را از آخرین پیامک باز کن.</p>
        <Button disabled>تأیید لغو دریافت</Button>
      </>
        : state === 'done' ? <p role="status">دیگر پیامک تبلیغاتی این کسب‌وکار را دریافت نمی‌کنی.</p>
        : state !== 'loading' && <>
          <p>با تأیید تو، دریافت پیامک تبلیغاتی این کسب‌وکار متوقف می‌شود.</p>
          {state === 'retry' && <p role="alert">لغو دریافت هنوز تأیید نشده است. دوباره تلاش کن.</p>}
          <Button disabled={state === 'sending'} onClick={() => void confirm()}>تأیید لغو دریافت</Button>
        </>}
    </section>
  </main>;
}
