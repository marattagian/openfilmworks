<script lang="ts">
  import { onMount, createEventDispatcher } from 'svelte'
  import { dndzone } from 'svelte-dnd-action'
  import { flip } from 'svelte/animate'

  const dispatch = createEventDispatcher()

  export let projectId: string
  export let colorVersion: number = 0
  export let sceneVersion: number = 0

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

  type StripColor = {
    id: string
    int_ext: string
    color: string
    day_moment_id: string
    day_moment_name: string
    is_default: boolean
    sort_order: number
  }

  let scenes: SceneDetail[] = []
  let colorMap: Record<string, string> = {}
  let loading = true
  let error = ''
  let saving = false
  let selectedSceneId: string | null = null

  onMount(async () => {
    await Promise.all([loadScenes(), loadColors()])
  })

  $: {
    colorVersion
    loadColors()
  }

  $: {
    sceneVersion
    if (sceneVersion > 0) loadScenes()
  }

  async function loadScenes() {
    try {
      const res = await fetch(`http://localhost:8765/api/projects/${projectId}/scenes/details`)
      if (!res.ok) throw new Error()
      scenes = (await res.json()) ?? []
    } catch {
      error = 'No se pudieron cargar las escenas'
    } finally {
      loading = false
    }
  }

  async function loadColors() {
    try {
      const res = await fetch(`http://localhost:8765/api/projects/${projectId}/strip-colors`)
      if (!res.ok) throw new Error()
      const colors: StripColor[] = await res.json()
      const map: Record<string, string> = {}
      for (const c of colors) {
        map[`${c.int_ext}__${c.day_moment_name}`] = c.color
      }
      colorMap = map
    } catch {
      // silencioso
    }
  }

  // Función pura que depende de colorMap — Svelte la recalcula cuando colorMap cambia
  function getStripStyle(intExt: string | null, dayMoment: string | null, _map: typeof colorMap): string {
    if (!intExt || !dayMoment) {
      return `background: transparent; --strip-text: var(--text-primary); border-color: var(--border-subtle);`
    }
    const hex = _map[`${intExt}__${dayMoment}`] ?? '#F5F5F5'
    const r = parseInt(hex.slice(1, 3), 16)
    const g = parseInt(hex.slice(3, 5), 16)
    const b = parseInt(hex.slice(5, 7), 16)
    const luminance = (0.299 * r + 0.587 * g + 0.114 * b) / 255
    const textColor = luminance > 0.6 ? '#1a1a18' : '#f0efe9'
    return `background: ${hex}; --strip-text: ${textColor}; border-color: transparent;`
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
      // silencioso
    } finally {
      saving = false
    }
  }

  function selectScene(id: string) {
    selectedSceneId = id
    dispatch('sceneSelect', { sceneId: id })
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
        <div
          class="strip"
          style={getStripStyle(scene.int_ext, scene.day_moment, colorMap)}
          class:selected={selectedSceneId === scene.id}
          animate:flip={{ duration: 150 }}
          on:click={() => selectScene(scene.id)}
        >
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
          <span class="col-location faded">—</span>
          <span class="col-cast cast-names">{scene.cast_names || "—"}</span>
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
  .stripboard { height: 100%; display: flex; flex-direction: column; overflow: hidden; position: relative; }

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
    gap: 2px;
  }

  .strip {
    display: grid;
    grid-template-columns: 36px 48px 80px 1fr 140px 120px 48px;
    min-height: 36px;
    align-items: center;
    padding: 4px;
    border-radius: 6px;
    border: 0.5px solid transparent;
    cursor: grab;
    transition: filter 0.1s;
    user-select: none;
    color: var(--strip-text);
  }
  .strip:hover { filter: brightness(0.96); }
  .strip:active { cursor: grabbing; }
  .strip.selected { box-shadow: inset 0 0 0 2px #3B82F6; }
  .cast-names { font-size: 10px; padding: 0 8px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; opacity: 0.75; color: inherit; }

  .scene-num { font-size: 11px; font-weight: 600; text-align: center; color: inherit; }
  .badge { font-size: 10px; font-weight: 500; border-radius: 4px; padding: 2px 5px; background: rgba(0,0,0,0.08); color: inherit; }
  .moment { font-size: 11px; padding: 0 4px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; color: inherit; opacity: 0.8; }

  .col-set { display: flex; flex-direction: column; justify-content: center; gap: 1px; padding: 0 8px; overflow: hidden; }
  .set-name { font-size: 12px; color: inherit; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .synopsis { font-size: 10px; color: inherit; opacity: 0.6; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }

  .col-location, .col-cast { font-size: 11px; padding: 0 8px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .faded { opacity: 0.4; color: inherit; }
  .pages { font-size: 11px; font-weight: 500; text-align: right; padding-right: 4px; font-variant-numeric: tabular-nums; color: inherit; opacity: 0.8; }

  .saving-indicator { position: absolute; bottom: 12px; right: 12px; font-size: 11px; color: var(--text-tertiary); }

  .state-center { display: flex; flex-direction: column; align-items: center; justify-content: center; height: 100%; gap: 6px; text-align: center; }
  .empty-title { font-size: 13px; font-weight: 500; color: var(--text-primary); }
  .muted { font-size: 12px; color: var(--text-tertiary); }
  .col-num { text-align: center; }
  .col-pages { text-align: right; }
</style>
