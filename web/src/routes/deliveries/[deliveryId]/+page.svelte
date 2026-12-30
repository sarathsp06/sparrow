<script lang="ts">
  import { page } from '$app/state';
  import { api, unwrap } from '#lib/services.js';
  import { getCategoryDisplay, formatAPIError, formatTimestamp } from '#lib/utils.js';
  import StatusBadge from '#lib/components/StatusBadge.svelte';
  import CopyableId from '#lib/components/CopyableId.svelte';
  import { onMount } from 'svelte';
  import type { components } from '#lib/api-types.js';

  type DeliveryItem = components["schemas"]["DeliveryItem"];

  let delivery: DeliveryItem | undefined = $state();
  let loading = $state(true);
  let error = $state('');

  const deliveryId = page.params.deliveryId ?? '';

  onMount(async () => {
    try {
      delivery = unwrap(await api.GET('/v1/deliveries/{delivery_id}', {
        params: { path: { delivery_id: deliveryId } },
      }));
    } catch (e: any) {
      error = formatAPIError(e, 'Failed to load delivery details');
    } finally {
      loading = false;
    }
  });

  function formatResponseCode(code: number): string {
    if (!code) return 'N/A';
    return String(code);
  }

  function formatResponseBody(body: string | undefined): string {
    if (!body) return 'No response body';
    try {
      return JSON.stringify(JSON.parse(body), null, 2);
    } catch {
      return body;
    }
  }
</script>

<svelte:head>
  <title>Delivery {deliveryId.substring(0, 8)}… | Sparrow</title>
</svelte:head>

<main class="mx-auto max-w-4xl px-4 sm:px-6 py-8">
    <nav class="flex items-center gap-2 text-sm text-muted mb-6">
        <a class="link" href="/deliveries">Deliveries</a>
        <span class="text-faint">/</span>
        <span class="text-text mono">{deliveryId.substring(0, 8)}…</span>
    </nav>

    {#if loading}
        <div class="animate-pulse space-y-4">
            <div class="h-8 bg-black/5 rounded w-64"></div>
            <div class="panel h-40 bg-black/[0.03]"></div>
        </div>
    {:else if error}
        <div class="panel p-4" role="alert" aria-live="assertive" style="border-color:color-mix(in srgb,var(--color-bad) 40%,transparent);background:color-mix(in srgb,var(--color-bad) 8%,var(--color-panel))">
            <p class="text-sm" style="color:var(--color-bad)">{error}</p>
        </div>
    {:else if delivery}
        <div class="flex flex-col sm:flex-row sm:items-end sm:justify-between gap-4 mb-6">
            <div>
                <p class="eyebrow mb-1.5">Traffic / Delivery</p>
                <h1 class="text-2xl">Delivery details</h1>
                <div class="mt-1.5"><CopyableId id={delivery.delivery_id} truncate={0} /></div>
            </div>
            <StatusBadge status={delivery.status} />
        </div>

        <div class="panel mb-6">
            <div class="grid grid-cols-1 sm:grid-cols-2">
                <div class="px-6 py-4 row-line sm:border-t-0 sm:border-r border-line">
                    <p class="eyebrow mb-1.5">Webhook</p>
                    <CopyableId id={delivery.webhook_id} href="/webhooks/{delivery.webhook_id}" truncate={0} />
                </div>
                <div class="px-6 py-4 row-line sm:border-t-0 border-line">
                    <p class="eyebrow mb-1.5">Event</p>
                    <CopyableId id={delivery.event_id} truncate={0} />
                </div>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 border-t border-line">
                <div class="px-6 py-4 row-line sm:border-t-0 sm:border-r border-line">
                    <p class="eyebrow mb-1.5">Response code</p>
                    <span class="text-xl font-semibold mono tnum" style="color:{(delivery.response_code ?? 0) >= 200 && (delivery.response_code ?? 0) < 300 ? 'var(--color-ok)' : (delivery.response_code ?? 0) >= 400 ? 'var(--color-bad)' : 'var(--color-muted)'}">
                        {formatResponseCode(delivery.response_code ?? 0)}
                    </span>
                </div>
                <div class="px-6 py-4 row-line sm:border-t-0 border-line">
                    <p class="eyebrow mb-1.5">Attempts</p>
                    <span class="text-xl font-semibold tnum text-text">{delivery.attempt_count} / {delivery.max_attempts}</span>
                </div>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 border-t border-line">
                <div class="px-6 py-4 row-line sm:border-t-0 sm:border-r border-line">
                    <p class="eyebrow mb-1.5">Created at</p>
                    <span class="mono tnum text-sm text-muted">{formatTimestamp(delivery.created_at)}</span>
                </div>
                <div class="px-6 py-4 row-line sm:border-t-0 border-line">
                    <p class="eyebrow mb-1.5">Last attempted</p>
                    <span class="mono tnum text-sm text-muted">{formatTimestamp(delivery.last_attempted_at)}</span>
                </div>
            </div>
            {#if delivery.expires_at}
                <div class="px-6 py-4 border-t border-line">
                    <p class="eyebrow mb-1.5">Expires at</p>
                    <span class="mono tnum text-sm text-muted">{formatTimestamp(delivery.expires_at)}</span>
                    {#if delivery.status === 'expired'}
                        <p class="text-xs text-muted mt-1.5">The event's TTL ran out before an attempt could start, so it was not sent.</p>
                    {/if}
                </div>
            {/if}
            {#if delivery.error_category && delivery.error_category !== 'success'}
                <div class="px-6 py-4 border-t border-line">
                    <p class="eyebrow mb-1.5">Error</p>
                    <p class="text-sm" style="color:var(--color-bad)">{getCategoryDisplay(delivery.error_category).label}: {delivery.error_message || 'No details'}</p>
                    {#if delivery.error_category === 'template_error'}
                        <p class="text-xs text-muted mt-1.5">The subscription's transform failed to render, so nothing was sent. This is not retried automatically and does not affect the webhook's health. Fix the template, then retry this delivery.</p>
                    {/if}
                </div>
            {/if}
            {#if delivery.template_error}
                <div class="px-6 py-4 border-t border-line">
                    <p class="eyebrow mb-1.5">Template error</p>
                    <pre class="panel-2 mono text-xs p-3 overflow-auto whitespace-pre-wrap text-text">{delivery.template_error}</pre>
                    {#if delivery.error_category !== 'template_error'}
                        <p class="text-xs text-muted mt-1.5">The subscription uses on_transform_error=fallback, so the default envelope was sent instead.</p>
                    {/if}
                </div>
            {/if}
            {#if delivery.status === 'paused'}
                <div class="px-6 py-4 border-t border-line">
                    <p class="eyebrow mb-1.5">Paused</p>
                    <p class="text-sm text-muted">Held because its webhook or subscription was paused{delivery.error_message ? '' : ' when it was due'}. It has not been sent and will not be sent until it is retried after resuming.</p>
                    {#if delivery.error_message}<p class="text-xs mono text-muted mt-1.5">{delivery.error_message}</p>{/if}
                </div>
            {/if}
            <div class="px-6 py-4 border-t border-line">
                <p class="eyebrow mb-2">Response body</p>
                <pre class="panel-2 mono text-xs p-4 overflow-auto max-h-64 text-text">{formatResponseBody(delivery.response_body)}</pre>
            </div>
        </div>
    {/if}
</main>
