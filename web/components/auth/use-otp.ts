"use client";
import { useEffect, useRef, useState } from 'react';
import { OTP_LENGTH, otpDigits } from '@/lib/otp-input';
import type { OTPChallenge } from '@/lib/api/contract';

type Receiver = {
  controller?: AbortController;
  timer?: ReturnType<typeof setTimeout>;
  suggestion?: string;
  challenge?: OTPChallenge;
};

function cancelReceiver(receiver: Receiver | null) {
  if (!receiver) return;
  if (receiver.timer !== undefined) clearTimeout(receiver.timer);
  receiver.controller?.abort();
  receiver.suggestion = undefined;
}

export function useOTP(verify: (challengeID: string, value: string) => Promise<void>, busy: boolean) {
  const [challenge, setChallenge] = useState<OTPChallenge | null>(null);
  const [code, setCode] = useState('');
  const receiver = useRef<Receiver | null>(null);
  const activeChallenge = useRef<OTPChallenge | null>(null);
  const attempts = useRef(new Set<string>());
  const posting = useRef(false);

  function stopReceiving() {
    cancelReceiver(receiver.current);
    receiver.current = null;
  }

  useEffect(() => {
    window.addEventListener('pagehide', stopReceiving);
    return () => {
      window.removeEventListener('pagehide', stopReceiving);
      stopReceiving();
      attempts.current.clear();
    };
  }, []);

  function startReception() {
    stopReceiving();
    const own: Receiver = {};
    receiver.current = own;
    if (!window.isSecureContext || window.top !== window || !('OTPCredential' in window) || !navigator.credentials?.get) return own;

    const controller = new AbortController();
    own.controller = controller;
    own.timer = setTimeout(() => {
      if (receiver.current === own) stopReceiving();
    }, 120_000);
    // Attach before requesting SMS. A provider can deliver before its HTTP
    // acknowledgement; don't apply a suggestion until our challenge exists.
    try {
      void navigator.credentials.get({
        otp: { transport: ['sms'] },
        signal: controller.signal,
      } as CredentialRequestOptions).then(credential => {
        if (receiver.current !== own || controller.signal.aborted) return;
        const value = (credential as (Credential & { code?: string }) | null)?.code;
        if (typeof value !== 'string') return;
        const digits = otpDigits(value);
        if (digits.length !== OTP_LENGTH) return;
        if (own.challenge) {
          if (activeChallenge.current === own.challenge && Date.now() < Date.parse(own.challenge.expires_at)) setCode(digits);
        } else {
          own.suggestion = digits;
        }
      }).catch(() => { /* Denied or unavailable; typing and paste stay usable. */ });
    } catch { /* Some engines reject unsupported credential options synchronously. */ }
    return own;
  }

  function acceptChallenge(own: Receiver, next: OTPChallenge) {
    // A listener can time out or be cancelled while the HTTP request is
    // completing; the newly issued challenge remains usable manually.
    const suggested = receiver.current === own ? own.suggestion : undefined;
    delete own.suggestion;
    own.challenge = next;
    activeChallenge.current = next;
    attempts.current.clear();
    setChallenge(next);
    setCode(!next.test_mode && Date.now() < Date.parse(next.expires_at) ? suggested ?? '' : '');
    if (next.test_mode && receiver.current === own) stopReceiving();
  }

  function clearChallenge() {
    stopReceiving();
    activeChallenge.current = null;
    attempts.current.clear();
    setChallenge(null);
    setCode('');
  }

  function changeCode(value: string) {
    stopReceiving();
    setCode(otpDigits(value));
  }

  async function submit(manual = false) {
    if (busy || posting.current || !challenge || activeChallenge.current !== challenge
      || code.length !== OTP_LENGTH || !(Date.now() < Date.parse(challenge.expires_at))
      || (!manual && attempts.current.has(code))) return;
    attempts.current.add(code);
    posting.current = true;
    stopReceiving();
    try { await verify(challenge.challenge_id, code); }
    finally { posting.current = false; }
  }

  useEffect(() => {
    void submit();
  });

  return { challenge, code, startReception, acceptChallenge, stopReceiving, clearChallenge, changeCode, submit };
}
