<script lang="ts">
  import { onMount } from 'svelte'
  import { dndzone } from 'svelte-dnd-action'
  import { flip } from 'svelte/animate'

  export let projectId: string

  type SceneDetail = {
    id: string
    scene_number: string
    pages: number
    synopsis: string | null
    script_order: number
    flags: string
    set_name: string | null
    int_ext: string | null
    day_moment: string | null
  }

  let scenes: SceneDetail[] = []
  let loading = true
  let error = ''
  let saving = false

  onMount(async () => {
    await loadScenes()
  })

  async function loadScenes() {
    try {
      const res = await fetch(`http://localhost:8765/api/projects/${projectId}/scenes/details`)
      if (!res.ok) throw new Error()
      scenes = await res.json()
    } catch {
      error = 'No se pudieron cargar las escenas'
    } finally {
      loading = false
    }
  }

  function handleDndConsider(e: CustomEvent) {
    scenes = e.detail.items
  }

  async function handleDndFinalize(e: CustomEvent) {
    scenes = e.detail.items
    await persistOrder()
  }

  async function persistOrder() {
    saving = true
    try {
      await Promise.all(
        scenes.map((scene, index) =>
          fetch(`http://localhost:8765/api/projects/${projectId}/scenes/${scene.id}/order`, {
            method: 'PATCH',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ script_order: index + 1 }),
          })
        )
      )
    } catch {
      // silencioso — el orden visual ya cambió, se reintenta al recargar
    } finally {
      saving = false
    }
  }

  function formatPages(pages: number): string {
    const eighths = Math.round(pages * 8)
    if (eighths === 8) return '1'
    if (eighths === 0) return '0'
    return `${eighths}/8`
  }
</script>

<div class="stripboard">
  {#if loading}
    <div class="state-center"><span class="muted">Cargando escenas...</span></div>
  {:else if error}
    <div class="state-center"><span class="muted">{error}</span></div>
  {:else if scenes.length === 0}
    <div class="state-center">
      <p class="empty-title">No hay escenas todavía</p>
      <p class="muted">Importá un guión para empezar</p>
    </div>
  {:else}
    <div class="header-row">
      <span class="col-num">#</span>
      <span class="col-intex">I/E</span>
      <span class="col-moment">Momento</span>
      <span class="col-set">Set</span>
      <span class="col-location">Locación</span>
      <span class="col-cast">Cast</span>
      <span class="col-pages">Págs.</span>
    </div>
    <div
      class="strips"
      use:dndzone={{ items: scenes, flipDurationMs: 150 }}
      on:consider={handleDndConsider}
      on:finalize={handleDndFinalize}
    >
      {#each scenes as scene (scene.id)}
        <div class="strip" animate:flip={{ duration: 150 }}>
          <span class="col-num scene-num">{scene.scene_number}</span>
          <span class="col-intex">
            <span class="badge">{scene.int_ext ?? '—'}</span>
          </span>
          <span class="col-moment moment">{scene.day_moment ?? '—'}</span>
          <span class="col-set">
            <span class="set-name">{scene.set_name ?? '—'}</span>
            {#if scene.synopsis}
              <span class="synopsis">{scene.synopsis}</span>
            {/if}
          </span>
          <span class="col-location muted">—</span>
          <span class="col-cast muted">—</span>
          <span class="col-pages pages">{formatPages(scene.pages)}</span>
        </div>
      {/each}
    </div>
    {#if saving}
      <div class="saving-indicator">Guardando orden...</div>
    {/if}
  {/if}
</div>

<style>
  .stripboard {
    height: 100%;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    position: relative;
  }

  .header-row {
    display: grid;
    grid-template-columns: 36px 48px 80px 1fr 140px 120px 48px;
    padding: 0 12px;
    height: 28px;
    align-items: center;
    border-bottom: 0.5px solid var(--border-subtle);
    flex-shrink: 0;
  }

  .header-row span {
    font-size: 10px;
    font-weight: 500;
    color: var(--text-tertiary);
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .strips {
    flex: 1;
    overflow-y: auto;
    padding: 6px 8px;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .strip {
    display: grid;
    grid-template-columns: 36px 48px 80px 1fr 140px 120px 48px;
    min-height: 36px;
    align-items: center;
    padding: 4px;
    border-radius: 6px;
    border: 0.5px solid var(--border-subtle);
    background: var(--bg-primary);
    cursor: grab;
    transition: border-color 0.1s, background 0.1s, box-shadow 0.1s;
    user-select: none;
  }
  .strip:hover {
    border-color: var(--border-medium);
    background: var(--bg-secondary);
  }
  .strip:active { cursor: grabbing; }

  .scene-num {
    font-size: 11px;
    font-weight: 600;
    color: var(--text-primary);
    text-align: center;
  }

  .badge {
    font-size: 10px;
    font-weight: 500;
    color: var(--text-secondary);
    background: var(--bg-secondary);
    border-radius: 4px;
    padding: 2px 5px;
  }

  .moment {
    font-size: 11px;
    color: var(--text-secondary);
    padding: 0 4px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .col-set {
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 1px;
    padding: 0 8px;
    overflow: hidden;
  }

  .set-name {
    font-size: 12px;
    color: var(--text-primary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .synopsis {
    font-size: 10px;
    color: var(--text-tertiary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .col-location {
    font-size: 11px;
    padding: 0 8px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .col-cast {
    font-size: 11px;
    padding: 0 8px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .pages {
    font-size: 11px;
    font-weight: 500;
    color: var(--text-secondary);
    text-align: right;
    padding-right: 4px;
    font-variant-numeric: tabular-nums;
  }

  .saving-indicator {
    position: absolute;
    bottom: 12px;
    right: 12px;
    font-size: 11px;
    color: var(--text-tertiary);
  }

  .state-center {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    gap: 6px;
    text-align: center;
  }

  .empty-title { font-size: 13px; font-weight: 500; color: var(--text-primary); }
  .muted { font-size: 12px; color: var(--text-tertiary); }
  .col-num { text-align: center; }
  .col-pages { text-align: right; }
</style>
