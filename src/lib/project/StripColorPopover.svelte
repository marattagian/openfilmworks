<script lang="ts">
  import { onMount, createEventDispatcher } from 'svelte'

  export let projectId: string

  const dispatch = createEventDispatcher()

  type StripColor = {
    id: string
    int_ext: string
    color: string
    day_moment_id: string
    day_moment_name: string
    is_default: boolean
    sort_order: number
  }

  const INT_EXT_ORDER = ['INT', 'EXT', 'INT/EXT']

  let colors: StripColor[] = []
  let loading = true
  let pendingUpdates: Record<string, string> = {}
  let hasPending = false

  onMount(async () => {
    await loadColors()
  })

  async function loadColors() {
    try {
      const res = await fetch(`http://localhost:8765/api/projects/${projectId}/strip-colors`)
      if (!res.ok) throw new Error()
      colors = await res.json()
    } catch {
      // silencioso
    } finally {
      loading = false
    }
  }

  $: grouped = groupByMoment(colors)

  function groupByMoment(colors: StripColor[]) {
    const moments: Record<string, { name: string; sort_order: number; entries: StripColor[] }> = {}
    for (const c of colors) {
      if (!moments[c.day_moment_name]) {
        moments[c.day_moment_name] = { name: c.day_moment_name, sort_order: c.sort_order, entries: [] }
      }
      moments[c.day_moment_name].entries.push(c)
    }
    return Object.values(moments)
      .sort((a, b) => a.sort_order - b.sort_order)
      .map(m => ({
        ...m,
        entries: INT_EXT_ORDER.map(ie => m.entries.find(e => e.int_ext === ie)).filter(Boolean) as StripColor[],
      }))
  }

  function handlePickerChange(color: StripColor, e: Event) {
    const input = e.target as HTMLInputElement
    const key = `${color.int_ext}__${color.day_moment_name}`
    pendingUpdates[key] = input.value
    pendingUpdates = pendingUpdates
    color.color = input.value
    colors = colors
    hasPending = true
  }

  function handleHexInput(color: StripColor, e: Event) {
    const input = e.target as HTMLInputElement
    const val = input.value.trim()
    if (/^#[0-9A-Fa-f]{6}$/.test(val)) {
      const key = `${color.int_ext}__${color.day_moment_name}`
      pendingUpdates[key] = val
      pendingUpdates = pendingUpdates
      color.color = val
      colors = colors
      hasPending = true
    }
  }

  async function saveAll() {
    const toSave = colors.filter(c => {
      const key = `${c.int_ext}__${c.day_moment_name}`
      return pendingUpdates[key] !== undefined
    })

    await Promise.all(
      toSave.map(color =>
        fetch(`http://localhost:8765/api/projects/${projectId}/strip-colors`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            int_ext: color.int_ext,
            day_moment_id: color.day_moment_id,
            color: color.color,
          }),
        })
      )
    )

    pendingUpdates = {}
    hasPending = false
    dispatch('updated')
  }

  function handleClickOutside(e: MouseEvent) {
    const target = e.target as HTMLElement
    if (!target.closest('.popover') && !target.closest('.color-btn')) {
      dispatch('close')
    }
  }
</script>

<svelte:window on:click={handleClickOutside} />

<div class="popover">
  <div class="popover-header">
    <span class="popover-title">Colores de tira</span>
    <button class="close-btn" on:click={() => dispatch('close')}>
      <svg width="12" height="12" viewBox="0 0 12 12" fill="none">
        <path d="M2 2l8 8M10 2L2 10" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/>
      </svg>
    </button>
  </div>

  {#if loading}
    <div class="loading">Cargando...</div>
  {:else}
    <div class="popover-body">
      <div class="ie-labels">
        <span></span>
        {#each INT_EXT_ORDER as ie}
          <span class="ie-label">{ie}</span>
        {/each}
      </div>

      {#each grouped as moment}
        <div class="moment-row">
          <span class="moment-name">{moment.name}</span>
          {#each moment.entries as color}
            <div class="color-cell">
              <div class="swatch-wrap">
                <label
                  class="swatch"
                  style="background: {color.color};"
                  title="Abrir color picker"
                >
                  <input
                    type="color"
                    value={color.color}
                    on:input={(e) => handlePickerChange(color, e)}
                    class="color-input"
                  />
                </label>
              </div>
              <input
                type="text"
                class="hex-input"
                value={color.color}
                maxlength={7}
                on:change={(e) => handleHexInput(color, e)}
                spellcheck={false}
              />
            </div>
          {/each}
        </div>
      {/each}
    </div>

    <div class="popover-footer">
      <button
        class="save-btn"
        class:has-pending={hasPending}
        disabled={!hasPending}
        on:click={saveAll}
      >
        {hasPending ? 'Guardar cambios' : 'Sin cambios pendientes'}
      </button>
    </div>
  {/if}
</div>

<style>
  .popover {
    position: absolute;
    left: 52px;
    bottom: 8px;
    width: 320px;
    background: var(--bg-primary);
    border: 0.5px solid var(--border-medium);
    border-radius: var(--radius-lg);
    overflow: hidden;
    z-index: 100;
    box-shadow: 0 4px 24px rgba(0,0,0,0.12);
  }

  .popover-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 14px;
    border-bottom: 0.5px solid var(--border-subtle);
  }

  .popover-title { font-size: 12px; font-weight: 500; color: var(--text-primary); }

  .close-btn {
    width: 20px;
    height: 20px;
    border-radius: 4px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-tertiary);
    transition: background 0.1s, color 0.1s;
  }
  .close-btn:hover { background: var(--bg-secondary); color: var(--text-primary); }

  .loading { padding: 20px; font-size: 12px; color: var(--text-tertiary); text-align: center; }

  .popover-body {
    padding: 12px 14px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .ie-labels {
    display: grid;
    grid-template-columns: 64px 1fr 1fr 1fr;
    gap: 6px;
    padding: 0 0 4px;
    border-bottom: 0.5px solid var(--border-subtle);
  }

  .ie-label {
    font-size: 10px;
    font-weight: 500;
    color: var(--text-tertiary);
    letter-spacing: 0.05em;
    text-align: center;
  }

  .moment-row {
    display: grid;
    grid-template-columns: 64px 1fr 1fr 1fr;
    gap: 6px;
    align-items: center;
  }

  .moment-name { font-size: 11px; font-weight: 500; color: var(--text-secondary); }

  .color-cell { display: flex; flex-direction: column; gap: 3px; align-items: center; }

  .swatch-wrap { position: relative; }

  .swatch {
    width: 28px;
    height: 28px;
    border-radius: 6px;
    border: 0.5px solid var(--border-medium);
    display: block;
    cursor: pointer;
    transition: filter 0.1s;
    overflow: hidden;
  }
  .swatch:hover { filter: brightness(0.92); }

  .color-input {
    position: absolute;
    inset: 0;
    opacity: 0;
    width: 100%;
    height: 100%;
    cursor: pointer;
    padding: 0;
    border: none;
  }

  .hex-input {
    width: 52px;
    height: 20px;
    font-size: 9px;
    font-family: var(--font-mono, monospace);
    color: var(--text-secondary);
    background: var(--bg-secondary);
    border: 0.5px solid var(--border-subtle);
    border-radius: 4px;
    text-align: center;
    padding: 0 2px;
    outline: none;
    transition: border-color 0.1s;
  }
  .hex-input:focus { border-color: var(--border-strong); }

  .popover-footer {
    padding: 10px 14px;
    border-top: 0.5px solid var(--border-subtle);
  }

  .save-btn {
    width: 100%;
    height: 30px;
    border-radius: var(--radius-md);
    font-size: 12px;
    font-weight: 500;
    background: var(--bg-secondary);
    color: var(--text-tertiary);
    border: 0.5px solid var(--border-subtle);
    transition: background 0.1s, color 0.1s, border-color 0.1s;
    cursor: default;
  }

  .save-btn.has-pending {
    background: var(--text-primary);
    color: var(--bg-primary);
    border-color: transparent;
    cursor: pointer;
  }
  .save-btn.has-pending:hover { opacity: 0.85; }
</style>
