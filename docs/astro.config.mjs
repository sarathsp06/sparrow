import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import sitemap from '@astrojs/sitemap';
import svelte from '@astrojs/svelte';
import mermaid from 'astro-mermaid';
import { pluginCollapsibleSections } from '@expressive-code/plugin-collapsible-sections';
import { satteri } from '@astrojs/markdown-satteri';
import starlightLlmsTxt from './src/lib/llms/starlight-llms-txt/index.mjs';
import { llmsBasePrompt, llmsRootDetails } from './src/lib/llms/prompts.mjs';
import { securityHead } from './src/lib/security-meta.mjs';
import { blogAlerts } from './src/lib/blog/alerts.mjs';
import { readdirSync, readFileSync } from 'node:fs';
import { parse as parseYaml } from 'yaml';

// Publish/update dates of the field notes, so the sitemap can carry <lastmod>
// for /blog/<slug>/ (the pages themselves are built from the same files).
const blogLastmod = Object.fromEntries(
  readdirSync('./src/blog')
    .filter((f) => /\.mdx?$/.test(f))
    .map((f) => {
      const fm = parseYaml(readFileSync(`./src/blog/${f}`, 'utf8').split(/^---$/m)[1] ?? '') ?? {};
      return [f.replace(/\.mdx?$/, ''), new Date(fm.updated ?? fm.pubDate)];
    }),
);

export default defineConfig({
  site: 'https://sarathsp06.github.io',
  base: '/sparrow',
  redirects: {
    '/tools': '/sparrow/tools/recipe-workbench/',
    '/tools/email-studio': '/sparrow/tools/recipe-workbench/',
  },
  markdown: {
    // Astro's default processor; Starlight, Expressive Code and Mermaid add their own plugins to it.
    processor: satteri({ mdastPlugins: [blogAlerts] }),
  },
  vite: {
    // The workbench imports the recipe catalog straight from satellites/recipes/*.yaml.
    server: { fs: { allow: ['..'] } },
  },
  integrations: [
    // Must come before starlight. Diagrams render in the browser from ```mermaid
    // blocks and follow the site's light/dark theme; public/diagram-viewer.js
    // opens one in a zoomable dialog on click.
    mermaid({
      autoTheme: true,
      enableLog: false,
      mermaidConfig: {
        fontFamily: "'Space Grotesk', ui-sans-serif, system-ui, sans-serif",
        flowchart: { htmlLabels: true, curve: 'basis', padding: 16, nodeSpacing: 50, rankSpacing: 60 },
      },
    }),
    starlight({
      title: 'Sparrow',
      logo: {
        src: './src/assets/favicon.svg',
      },
      description: 'Open-source, self-hosted webhooks as a service: webhook delivery with retries, signing and a customer portal',
      routeMiddleware: './src/route-data.ts',
      plugins: [starlightLlmsTxt({
        projectName: 'Sparrow',
        description: llmsBasePrompt,
        details: llmsRootDetails,
      })],
      social: [
        {
          icon: 'github',
          label: 'GitHub',
          href: 'https://github.com/sarathsp06/sparrow',
        },
      ],
      editLink: { baseUrl: 'https://github.com/sarathsp06/sparrow/edit/main/docs/' },

      sidebar: [
        {
          label: 'Getting Started',
          items: [
            { slug: 'getting-started/why-sparrow' },
            { slug: 'getting-started/for-decision-makers' },
            { slug: 'getting-started/installation' },
            { slug: 'getting-started/quickstart' },
            { slug: 'getting-started/how-it-works' },
            { slug: 'getting-started/configuration' },
          ],
        },
        {
          label: 'Guides',
          items: [
            { slug: 'guides/verify-signatures' },
            { slug: 'guides/payload-transformation' },
            { slug: 'guides/event-type-versioning' },
            { slug: 'guides/event-type-export-import' },
            { slug: 'guides/subscription-pause' },
            { slug: 'guides/webhook-health-alerts' },
            { slug: 'guides/portal-embedding' },
          ],
        },
        {
          label: 'Satellites',
          items: [
            { slug: 'satellites' },
            { slug: 'satellites/cli' },
            { slug: 'satellites/recipes' },
            { slug: 'satellites/sources' },
            { slug: 'satellites/sinks' },
          ],
        },
        {
          label: 'Field notes',
          link: '/blog/',
          badge: { text: 'Blog', variant: 'tip' },
        },
        {
          label: 'Interactive Apps',
          items: [
            { label: 'Recipe Workbench', link: '/tools/recipe-workbench/' },
          ],
        },
        {
          label: 'API Reference',
          link: '/reference/api',
          badge: { text: 'OpenAPI', variant: 'note' },
        },
        {
          label: 'Reference',
          items: [
            { slug: 'reference/client-libraries' },
            { slug: 'reference/template-functions' },
            { slug: 'reference/api-errors' },
            { slug: 'reference/error-classification' },
            { slug: 'reference/benchmarking' },
            { slug: 'reference/architecture' },
            { slug: 'reference/security' },
            { slug: 'reference/compatibility' },
            { slug: 'reference/layered-architecture' },
          ],
        },
        {
          label: 'Deployment',
          items: [
            { slug: 'deployment/production' },
            { slug: 'deployment/upgrading-to-1-0' },
            { slug: 'deployment/docker-compose' },
            { slug: 'deployment/access' },
            { slug: 'deployment/separate-ui' },
            { slug: 'deployment/security' },
          ],
        },
      ],
      components: {
        Footer: './src/components/Footer.astro',
        PageTitle: './src/components/PageTitle.astro',
      },
      head: [
        ...securityHead,
        { tag: 'script', attrs: { src: '/sparrow/diagram-viewer.js', defer: true } },
        {
          tag: 'link',
          attrs: {
            rel: 'alternate',
            type: 'text/markdown',
            href: '/sparrow/llms.txt',
            title: 'llms.txt',
          },
        },
      ],
      customCss: ['./src/styles/custom.css'],
      expressiveCode: {
        themes: ['github-light', 'github-dark'],
        useStarlightDarkModeSwitch: true,
        // Fold long output with `collapse={1-20}` on the opening fence.
        plugins: [pluginCollapsibleSections()],
        styleOverrides: {
          borderColor: 'var(--sp-outline-variant, #e4e2dd)',
          borderRadius: '0.5rem',
          codeBackground: 'var(--sp-code-bg, #f3f1ec)',
          frames: {
            terminalTitlebarBackground: 'var(--sp-surface-container-high, #f3f1ec)',
            terminalTitlebarBorderBottomColor: 'var(--sp-outline-variant, #e4e2dd)',
            terminalTitlebarDotsForeground: 'var(--sp-border-hover, #cfccc4)',
            terminalBackground: 'var(--sp-code-bg, #f3f1ec)',
            editorTabBarBackground: 'var(--sp-surface-container-high, #f3f1ec)',
            editorActiveTabBackground: 'var(--sp-code-bg, #f3f1ec)',
            editorActiveTabIndicatorTopColor: 'var(--sp-brand-primary-text, #b06a10)',
            editorTabBarBorderBottomColor: 'var(--sp-outline-variant, #e4e2dd)',
            frameBoxShadowCssValue: 'none',
          },
        },
      },
    }),
    sitemap({
      filter: (page) => !page.includes('/blog/tags/'),
      serialize: (item) => {
        const m = item.url.match(/\/blog\/([^/]+)\/$/);
        const lastmod = m && blogLastmod[m[1]];
        return lastmod && !Number.isNaN(lastmod.valueOf()) ? { ...item, lastmod: lastmod.toISOString() } : item;
      },
    }),
    svelte(),
  ],
});
