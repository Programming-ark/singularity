'use client';

import { Check, Copy } from 'lucide-react';
import { useEffect, useState } from 'react';

export default function CopyButton({ value, label = 'Copy code' }) {
  const [message, setMessage] = useState('');
  useEffect(() => {
    if (!message) return;
    const timer = setTimeout(() => setMessage(''), 2000);
    return () => clearTimeout(timer);
  }, [message]);

  async function copy() {
    try {
      await navigator.clipboard.writeText(value || window.location.href);
      setMessage('Copied');
    } catch {
      setMessage(value ? 'Select code to copy' : 'Copy the address bar');
    }
  }

  return <button className="copy" type="button" title={label} aria-label={label} onClick={copy}>
    <span aria-live="polite">{message}</span>
    {message === 'Copied' ? <Check size={16}/> : <Copy size={16}/>}
  </button>;
}
