'use client';

import { useEffect, useState } from 'react';

export default function CopyButton({ value }) {
  const [status, setStatus] = useState('Copy');

  useEffect(() => {
    if (status === 'Copy') return;
    const timer = setTimeout(() => setStatus('Copy'), 2200);
    return () => clearTimeout(timer);
  }, [status]);

  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      setStatus('Copied');
    } catch {
      setStatus('Select to copy');
    }
  }

  return <button type="button" className="copy" onClick={copy} aria-live="polite">{status}</button>;
}
