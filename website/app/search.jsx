'use client';

import { useEffect, useRef, useState } from 'react';
import { ArrowUpRight, Search, X } from 'lucide-react';

function matches(pages, query) {
  const term = query.trim().toLowerCase();
  if (!term) return pages.filter(p => ['Introduction', 'Installation', 'Quickstart', 'Shell integration', 'CLI reference'].includes(p.title));
  const words = term.split(/\s+/);
  return pages.flatMap(page => {
    const parts = [{ title: '', text: page.summary }, ...page.sections];
    return parts.flatMap(part => {
      const label = (page.title + ' ' + part.title).toLowerCase();
      const text = part.text.toLowerCase();
      if (!words.every(word => label.includes(word) || text.includes(word))) return [];
      const command = term.startsWith('-') || term.startsWith('singularity ');
      const score = (label.includes(term) ? 12 : 0) + (text.includes(term) ? 6 : 0)
        + words.filter(word => label.includes(word)).length + (part.id ? 0 : 2)
        + (command && page.href === '/docs/commands/' ? 4 : 0)
        + (part.example ? 1 : 0);
      const start = Math.max(0, text.indexOf(term) - 23);
      return [{
        title: part.title || page.title,
        group: part.id ? page.title : page.group,
        href: page.href + (part.id ? '#' + part.id : ''),
        summary: (start ? '…' : '') + part.text.slice(start, start + 115),
        score,
      }];
    });
  }).sort((a, b) => b.score - a.score).slice(0, 24);
}

export default function SearchBox({ pages }) {
  const dialog = useRef(null);
  const input = useRef(null);
  const [query, setQuery] = useState('');
  const [active, setActive] = useState(0);
  const [modifier, setModifier] = useState('Ctrl');
  const results = matches(pages, query);

  function show() {
    setQuery('');
    setActive(0);
    dialog.current.showModal();
    input.current.focus();
    dialog.current.querySelector('.results').scrollTop = 0;
  }

  useEffect(() => {
    if (/Mac|iPhone|iPad/.test(navigator.platform)) setModifier('⌘');
    function shortcut(event) {
      if (event.target.matches('input,textarea,select,[contenteditable]')) return;
      if (((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') || event.key === '/') {
        event.preventDefault();
        if (!document.querySelector('dialog[open]')) show();
      }
    }
    document.addEventListener('keydown', shortcut);
    return () => document.removeEventListener('keydown', shortcut);
  }, []);

  function choose(event) {
    if (!results.length || event.nativeEvent.isComposing) return;
    if (event.key === 'Enter') {
      event.preventDefault();
      dialog.current.querySelector('#match-' + active)?.click();
    } else if (['ArrowUp', 'ArrowDown'].includes(event.key)) {
      event.preventDefault();
      const next = (active + (event.key === 'ArrowUp' ? -1 : 1) + results.length) % results.length;
      setActive(next);
      dialog.current.querySelector('#match-' + next)?.scrollIntoView({ block: 'nearest' });
    }
  }

  return <>
    <button className="open-search" aria-label="Search documentation" onClick={show}><Search size={17}/><span>Search docs...</span><kbd>{modifier} K</kbd></button>
    <dialog className="search" ref={dialog} aria-label="Search documentation" onClick={e => { if (e.target === dialog.current) dialog.current.close(); }}>
      <div>
        <div className="search-row"><Search size={20}/>
          <input ref={input} placeholder="Search guides and commands..." value={query} aria-label="Search guides and commands"
            role="combobox" aria-expanded="true" aria-controls="matches" aria-autocomplete="list"
            aria-activedescendant={results.length ? 'match-' + active : undefined}
            onKeyDown={choose} onChange={e => { setQuery(e.target.value); setActive(0); dialog.current.querySelector('.results').scrollTop = 0; }}/>
          <button className="icon" aria-label="Close search" onClick={() => dialog.current.close()}><X size={18}/></button>
        </div>
        <div className="results">
          <small role="status">{!query.trim() ? 'Suggested pages' : results.length ? 'Search results' : 'No matching pages. Try a shorter command or topic.'}</small>
          <div id="matches" role="listbox" aria-label="Documentation results">
            {results.map((entry, i) => <a href={entry.href} key={entry.href} id={'match-' + i}
              role="option" aria-selected={i === active} onMouseMove={() => setActive(i)} onClick={() => dialog.current.close()}>
              <div><span>{entry.group} / </span>{entry.title}<ArrowUpRight size={15}/></div>
              <p>{entry.summary}</p>
            </a>)}
          </div>
        </div>
        <div className="search-help">↑ ↓ Navigate <span>↵ Open</span><span>Esc Close</span></div>
      </div>
    </dialog>
  </>;
}
