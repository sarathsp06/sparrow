import type { APIContext } from 'astro';
import { getCollection } from 'astro:content';
import micromatch from 'micromatch';
import { starlightLllmsTxtContext } from 'virtual:starlight-llms-txt/context';
import { entryToMarkdownPage } from './entryToSimpleMarkdown';
import { defaultLang, isDefaultLocale } from './utils';

const collator = new Intl.Collator(defaultLang);

export async function generateLlmsTxt(
  context: APIContext,
  {
    minify,
    description,
    exclude,
    include,
  }: {
    minify: boolean;
    description: string | undefined;
    exclude?: string[] | undefined;
    include?: string[] | undefined;
  }
): Promise<string> {
  let docs = await getCollection('docs', (doc) => isDefaultLocale(doc) && !doc.data.draft);
  if (include) docs = docs.filter((doc) => micromatch.isMatch(doc.id, include));
  if (exclude) docs = docs.filter((doc) => !micromatch.isMatch(doc.id, exclude));
  const { promote, demote, pageSeparator } = starlightLllmsTxtContext;
  const prioritizePages = (id: string) => {
    const demoted = demote.findIndex((expr) => micromatch.isMatch(id, expr));
    const promoted = demoted > -1 ? -1 : promote.findIndex((expr) => micromatch.isMatch(id, expr));
    const prefixLength = (promoted > -1 ? promote.length - promoted : 0) + demote.length - demoted - 1;
    return '_'.repeat(prefixLength) + id;
  };
  docs.sort((a, b) => collator.compare(prioritizePages(a.id), prioritizePages(b.id)));
  const segments: string[] = [];
  for (const doc of docs) {
    segments.push(await entryToMarkdownPage(doc, context, minify));
  }
  if (description) segments.unshift(description);
  return segments.join(pageSeparator);
}
