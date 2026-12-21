import { ArrowLeft, ArrowRight, ArrowUpRight, ChevronRight, CircleHelp, Hash, Info, PencilLine, Terminal } from 'lucide-react';
import { pages, navigation, repo } from './guide';
import { Header, Outline, Sidebar } from './navigation';
import Downloads from './downloads';
import CopyButton from './copy-button';
import ModeExample from './mode-example';

function Code({ lang, code }) {
  const lines = code.split('\n');
  return <div className="codebox">
    <div><Terminal size={15}/>{lang === 'bash' ? 'Bash' : lang === 'powershell' ? 'PowerShell' : lang.toUpperCase()}<CopyButton value={code}/></div>
    <pre tabIndex={0}><code>{lines.map((line, index) => {
      const parts = line.split(/("[^"]*"|'[^']*'|--?[a-z-]+\b|^\s*\w+:(?=\s|$)|^(?:singularity|git|go|export|mkdir|printf|cd)\b|^#.*$)/g);
      return <span key={index}>{parts.map((part, i) => {
        if (i % 2 === 0) return part;
        const tone = /^['"]/.test(part) ? 'string' : part.startsWith('-') ? 'flag' : part.startsWith('#') ? 'comment' : 'keyword';
        return <span key={i} className={tone}>{part}</span>;
      })}{index < lines.length - 1 && '\n'}</span>;
    })}</code></pre>
  </div>;
}

function Content({ page }) {
  return <>
    <div className="crumbs"><a href="/">Docs</a><ChevronRight size={14}/>{page.group}</div>
    <h1>{page.title}</h1>
    <p className="lead">{page.summary}</p>
    {page.slug === 'introduction' && <div className="landscape" aria-hidden="true"/>}
    {page.sections.map(({ id, title, blocks }) => <section key={id} id={id}>
      <h2><a href={'#' + id}><Hash aria-hidden="true" size={20}/>{title}</a></h2>
      {blocks.map(({ type, lang, code, html }, i) => {
        if (code !== undefined) return <Code key={i} lang={lang} code={code}/>;
        if (type === 'blockquote') return <div key={i} className="tip"><Info size={18}/><div dangerouslySetInnerHTML={{ __html: html }}/></div>;
        return <div key={i} className={type === 'table' ? 'table-wrap' : 'prose'} dangerouslySetInnerHTML={{ __html: html }}/>;
      })}
      {page.slug === 'installation' && id === 'downloads' && <Downloads/>}
      {page.slug === 'consolidation' && id === 'compare-the-modes' && <ModeExample/>}
    </section>)}
  </>;
}

export default function Article({ page }) {
  const index = pages.indexOf(page);
  const links = page.sections.map(({ title, id }) => ({ title, id }));
  const prev = pages[index - 1];
  const next = pages[index + 1];
  return <>
    <a href="#main" className="skip">Skip to guide</a>
    <Header pages={navigation} slug={page.slug} repo={repo}/>
    <div className="grid">
      <Sidebar pages={navigation} current={page.href}/>
      <main id="main">
        <details className="compact-outline">
          <summary>On this page</summary>
          {links.map(({ id, title }) => <a key={id} href={'#' + id}>{title}</a>)}
        </details>
        <article><Content page={page}/></article>
        <nav className="pager" aria-label="Chapters">
          {prev && <a href={prev.href}><ArrowLeft size={18}/><span><small>Previous</small>{prev.title}</span></a>}
          {next && <a className="next" href={next.href}><span><small>Next</small>{next.title}</span><ArrowRight size={18}/></a>}
        </nav>
        <footer>Singularity <span>•</span> Alpha documentation <a href={repo + '/issues'}>Give feedback <ArrowUpRight size={14}/></a></footer>
      </main>
      <aside className="right">
        <Outline links={links}/>
        <div className="resources">
          <a href={repo + '/edit/main/website/content/' + page.slug + '.md'}><PencilLine size={15}/>Edit this page<ArrowUpRight size={13}/></a>
          <a href={repo + '/issues/new'}><CircleHelp size={15}/>Report an issue<ArrowUpRight size={13}/></a>
        </div>
      </aside>
    </div>
  </>;
}
