import { notFound } from 'next/navigation';
import Article from '../../article';
import { pages } from '../../guide';

export const dynamicParams = false;

export function generateStaticParams() {
  return pages.slice(1).map(({ slug }) => ({ slug }));
}

async function getPage(params) {
  const { slug } = await params;
  return pages.find(page => page.slug === slug) ?? notFound();
}

export async function generateMetadata({ params }) {
  const page = await getPage(params);
  return { title: page.title, description: page.summary };
}

export default async function Chapter({ params }) {
  return <Article page={await getPage(params)} />;
}
