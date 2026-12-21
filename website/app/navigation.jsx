'use client';

import { useEffect, useRef, useState } from 'react';
import { ArrowUpRight, BookOpen, ChevronDown, GitPullRequest, Github, Layers, List, Menu, Moon, Rocket, Sun, Terminal, X } from 'lucide-react';
import SearchBox from './search';

const chapterIcons = [Rocket, Layers, GitPullRequest, Terminal, BookOpen];

function Contents({ pages, current }) {
  return <nav aria-label="Guide chapters">
    {[...new Set(pages.map(page => page.group))].map((group, i) => {
      const Icon = chapterIcons[i];
      return <details open key={group}>
        <summary><Icon size={17}/>{group}<ChevronDown size={14}/></summary>
        <div>{pages.filter(page => page.group === group).map(page =>
          <a key={page.href} href={page.href} aria-current={current === page.href ? 'page' : undefined}>{page.title}</a>)}</div>
      </details>;
    })}
  </nav>;
}

export function Sidebar({ pages, current }) {
  const ref = useRef(null);
  useEffect(() => {
    const sidebar = ref.current;
    try { sidebar.scrollTop = Number(sessionStorage.getItem('sg-scroll')); } catch {}
    const selected = sidebar.querySelector('[aria-current]');
    if (selected && (selected.offsetTop < sidebar.scrollTop || selected.offsetTop + 50 > sidebar.scrollTop + sidebar.clientHeight))
      sidebar.scrollTop = selected.offsetTop - sidebar.clientHeight / 2;
    function save() {
      try { sessionStorage.setItem('sg-scroll', sidebar.scrollTop); } catch {}
    }
    window.addEventListener('pagehide', save);
    return () => window.removeEventListener('pagehide', save);
  }, [current]);
  return <aside className="sidebar" ref={ref}><Contents pages={pages} current={current}/></aside>;
}

export function Header({ pages, repo, slug }) {
  const drawer = useRef(null);
  const [dark, setDark] = useState(false);
  useEffect(() => {
    setDark(document.documentElement.dataset.theme === 'dark');
    if (slug !== 'introduction') return;
    const old = { downloads: 'installation/#downloads', quickstart: 'quickstart/', workflow: 'handoffs/',
      workspace: 'recovery/', implemented: 'commands/', planned: 'roadmap/', direction: 'roadmap/' };
    const target = old[location.hash.slice(1)];
    if (typeof target === 'string') location.replace('/docs/' + target);
  }, [slug]);

  function switchTheme() {
    const theme = dark ? 'light' : 'dark';
    document.documentElement.dataset.theme = theme;
    try { localStorage.setItem('sg-theme', theme); } catch {}
    setDark(!dark);
  }

  const links = <nav className="top-links" aria-label="Main">
    <a href="/" className={slug !== 'commands' && slug !== 'installation' ? 'active' : ''}>Documentation</a>
    <a href="/docs/commands/" className={slug === 'commands' ? 'active' : ''}>CLI reference</a>
    <a href="/docs/installation/#downloads" className={slug === 'installation' ? 'active' : ''}>Downloads</a>
  </nav>;
  return <header><div className="bar">
    <button className="icon open-menu" aria-label="Open navigation" onClick={() => drawer.current.showModal()}><Menu size={22}/></button>
    <a className="brand" href="/"><img src="/icon.svg" alt="" width="36" height="36"/>Singularity<span>Alpha</span></a>
    {links}
    <SearchBox pages={pages}/>
    <div className="utilities">
      <a className="icon github" href={repo} aria-label="Singularity on GitHub" title="GitHub"><Github size={20}/></a>
      <button className="icon" onClick={switchTheme} title="Toggle theme" aria-label={'Switch to ' + (dark ? 'light' : 'dark') + ' theme'}>
        {dark ? <Moon size={20}/> : <Sun size={21}/>}
      </button>
    </div>
    <dialog className="drawer" aria-label="Site navigation" ref={drawer} onClick={e => {
      if (e.target === drawer.current || e.target.closest('a')) drawer.current.close();
    }}>
      <div><div className="drawer-top">Documentation<button className="icon" aria-label="Close navigation" onClick={() => drawer.current.close()}><X size={20}/></button></div>
        {links}<Contents pages={pages} current={slug === 'introduction' ? '/' : '/docs/' + slug + '/'}/>
        <a href={repo}>GitHub <ArrowUpRight size={14}/></a>
      </div>
    </dialog>
  </div></header>;
}

export function Outline({ links }) {
  const [active, setActive] = useState(links[0].id);
  useEffect(() => {
    const sections = links.map(link => document.getElementById(link.id));
    function update() {
      const atEnd = window.scrollY + window.innerHeight >= document.documentElement.scrollHeight - 2;
      const current = atEnd ? sections.at(-1) : sections.findLast(section => section.getBoundingClientRect().top < 135);
      setActive((current || sections[0]).id);
    }
    update();
    window.addEventListener('scroll', update, { passive: true });
    window.addEventListener('resize', update);
    return () => { window.removeEventListener('scroll', update); window.removeEventListener('resize', update); };
  }, [links]);
  return <nav className="outline" aria-label="On this page">
    <strong><List size={16}/>On this page</strong>
    {links.map(({ title, id }) => <a key={id} href={'#' + id} aria-current={active === id ? 'location' : undefined}>{title}</a>)}
  </nav>;
}
