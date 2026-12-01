import './globals.css';

export const metadata = {
  title: 'Singularity Documentation',
  description: 'Learn how to use Singularity for ownership-aware Git workflows.',
};

export default function RootLayout({ children }) {
  return <html lang="en"><body>{children}</body></html>;
}
