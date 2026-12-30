// Each docs page as Markdown at its own URL plus .md (/reference/api-errors.md),
// for the Copy Markdown button (src/components/PageTitle.astro) and for agents.
import type { APIRoute, GetStaticPaths } from 'astro';
import { getCollection } from 'astro:content';
import { entryToMarkdownPage, entryUrl } from '../lib/llms/starlight-llms-txt/entryToSimpleMarkdown';

export const getStaticPaths: GetStaticPaths = async () =>
  (await getCollection('docs', (entry) => !entry.data.draft)).map((entry) => ({
    params: { slug: entry.id },
    props: { entry },
  }));

export const GET: APIRoute = async (context) => {
  const { entry } = context.props;
  const markdown = await entryToMarkdownPage(entry, context);
  return new Response(`${markdown}\n\n---\n\nSource: ${entryUrl(entry, context)}\n`, {
    headers: { 'Content-Type': 'text/markdown; charset=utf-8' },
  });
};
