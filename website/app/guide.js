import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { marked } from 'marked';

export const repo = 'https://github.com/Programming-ark/singularity';
const chapters = [
  ['Getting started', ['introduction', 'installation', 'quickstart', 'existing-projects']],
  ['Core concepts', ['domains', 'reflections', 'workspaces', 'consolidation']],
  ['Collaboration', ['handoffs', 'reviews', 'remotes', 'source', 'signed-reviews']],
  ['Developer tools', ['shell', 'inbox', 'recovery']],
  ['Reference', ['commands', 'policy', 'troubleshooting', 'roadmap']],
];

// Only repository-authored Markdown enters the renderer. Split at headings
// so the outline and search anchors always agree with the exported HTML.
function readGuide(slug, group) {
  const source = readFileSync(join(process.cwd(), 'content', slug + '.md'), 'utf8');
  const tokens = marked.lexer(source).filter(token => token.type !== 'space');
  const heading = tokens.shift();
  const summary = tokens.shift();
  if (heading?.depth !== 1 || summary?.type !== 'paragraph') throw new Error('Missing title or summary in ' + slug);
  const sections = [];
  for (const token of tokens) {
    if (token.type === 'heading' && token.depth === 2) {
      const id = token.text.toLowerCase().replace(/[^a-z0-9 ]/g, '').trim().replace(/ +/g, '-');
      if (!id || sections.some(item => item.id === id)) throw new Error('Invalid section ID in ' + slug);
      sections.push({ id, title: token.text, blocks: [], text: '' });
    } else {
      const section = sections.at(-1);
      section.text += (token.type === 'code' ? token.text : token.raw) + ' ';
      if (token.type === 'code') {
        section.blocks.push({ lang: token.lang, code: token.text });
      } else {
        section.blocks.push({ type: token.type, html: marked.parser([token]) });
      }
    }
  }
  return { slug, group, title: heading.text, summary: summary.text, sections,
    href: slug === 'introduction' ? '/' : '/docs/' + slug + '/' };
}

export const pages = chapters.flatMap(([group, slugs]) => slugs.map(slug => readGuide(slug, group)));
export const navigation = pages.map(({ title, group, href, summary, sections }) => ({
  title, group, href, summary,
  sections: sections.map(({ title, id, text, blocks }) => ({ title, id,
    example: blocks.some(block => block.code !== undefined),
    text: text.replace(/\]\([^)]+\)/g, '').replace(/[`*|[\]]/g, ' ').replace(/\s+/g, ' ').trim()
  })),
}));
