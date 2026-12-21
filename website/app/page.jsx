import Article from './article';
import { pages } from './guide';

export const metadata = { title: pages[0].title, description: pages[0].summary };

export default function Home() {
  return <Article page={pages[0]} />;
}
