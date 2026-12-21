'use client';

import { useState } from 'react';
import { GitBranch } from 'lucide-react';

export default function ModeExample() {
  const [mode, setMode] = useState('wait');
  const [decision, setDecision] = useState('Pending');
  const approved = decision === 'Approved';
  const held = decision === 'Pending' ? 'Waiting' : 'Withheld';
  return <div className="example">
    <div className="example-select">
      <label>Consolidation mode<select value={mode} onChange={e => setMode(e.target.value)}>
        <option value="wait">Wait</option><option value="split">Split</option>
      </select></label>
      <label>Finance review<select value={decision} onChange={e => setDecision(e.target.value)}>
        {['Pending', 'Approved', 'Rejected'].map(status => <option key={status}>{status}</option>)}
      </select></label>
    </div>
    <div aria-live="polite">
      <strong><GitBranch size={17}/> After consolidation into users</strong>
      <div><code>users/sign-in.txt</code><span>{mode === 'split' || approved ? 'Applied' : held}</span></div>
      <div><code>finance/report.txt</code><span>{approved ? 'Applied' : held}</span></div>
    </div>
  </div>;
}
