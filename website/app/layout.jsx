import { GeistSans } from 'geist/font/sans';
import { GeistMono } from 'geist/font/mono';
import './globals.css';

export const metadata = {
  title: { template: '%s · Singularity Docs', default: 'Singularity Docs' },
  description: 'Learn how to use Singularity for ownership-aware Git workflows.',
};

export default function RootLayout({ children }) {
  return <html lang="en" className={GeistSans.variable + ' ' + GeistMono.variable} suppressHydrationWarning>
    <head><script dangerouslySetInnerHTML={{ __html: `try { if (localStorage.getItem('sg-theme') === 'dark') document.documentElement.dataset.theme = 'dark' } catch {}` }} /></head>
    <body>{children}</body>
  </html>;
}
