<script lang="ts">
  import { createEventDispatcher } from 'svelte'
  import Stripboard from './Stripboard.svelte'
  import ScriptViewer from './ScriptViewer.svelte'
  import Breakdown from './Breakdown.svelte'

  export let activeLayout: string
  export let splitActive: boolean
  export let projectId: string
  export let colorVersion: number = 0

  const dispatch = createEventDispatcher()

  const panelLabels: Record<string, string> = {
    breakdown: 'Breakdown',
    schedule: 'Stripboard',
    oneliner: 'One-liner',
    script: 'Guión',
  }

  const panelOptions = [
    { id: 'breakdown', label: 'Breakdown' },
    { id: 'schedule', label: 'Stripboard' },
    { id: 'oneliner', label: 'One-liner' },
  ]

  let secondPanel = 'breakdown'
  let showSecondDropdown = false
  let selectedSceneIndex: number | null = null
  let selectedSceneId: string | null = null
  let sceneVersion = 0

  $: availableForSecond = panelOptions.filter(p => p.id !== activeLayout)
  $: if (!availableForSecond.find(p => p.id === secondPanel)) {
    secondPanel = availableForSecond[0]?.id ?? 'schedule'
  }

  // Breakdown siempre abre con split — guión izquierda, breakdown derecha
  $: isBreakdown = activeLayout === 'breakdown'

  function toggleSplit() {
    dispatch('splitToggle')
  }

  function selectSecondPanel(id: string) {
    secondPanel = id
    showSecondDropdown = false
  }

  function handleClickOutside(e: MouseEvent) {
    const target = e.target as HTMLElement
    if (!target.closest('.dropdown-wrap')) {
      showSecondDropdown = false
    }
  }

  function handleSceneSelect(index: number) {
    selectedSceneIndex = index
  }

  function handleSceneSelectFromStrip(e: CustomEvent) {
    selectedSceneId = e.detail.sceneId
  }

  function handleSceneUpdated() {
    sceneVersion++
  }
</script>

<svelte:window on:click={handleClickOutside} />

<div class="container">
  {#if isBreakdown}
    <!-- Breakdown: guión izquierda, formulario derecha -->
    <div class="panel">
      <div class="panel-header">
        <span class="panel-title">Guión</span>
      </div>
      <div class="panel-body">
        <ScriptViewer {projectId} {selectedSceneIndex} />
      </div>
    </div>
    <div class="divider"></div>
    <div class="panel">
      <div class="panel-header">
        <span class="panel-title">Breakdown</span>
      </div>
      <div class="panel-body">
        {#key selectedSceneId}
        <Breakdown {projectId} {selectedSceneId} on:sceneUpdated={handleSceneUpdated} />
        {/key}
      </div>
    </div>
  {:else}
    <!-- Otros layouts -->
    <div class="panel">
      <div class="panel-header">
        <span class="panel-title">{panelLabels[activeLayout] ?? activeLayout}</span>
        <div class="panel-actions">
          <button
            class="layout-btn"
            class:active={!splitActive}
            on:click={() => splitActive && toggleSplit()}
            title="Panel único"
          >
            <svg width="11" height="11" viewBox="0 0 11 11" fill="none">
              <rect x="1" y="1" width="9" height="9" rx="1.5" stroke="currentColor" stroke-width="1"/>
            </svg>
          </button>
          <button
            class="layout-btn"
            class:active={splitActive}
            on:click={() => !splitActive && toggleSplit()}
            title="Split"
          >
            <svg width="11" height="11" viewBox="0 0 11 11" fill="none">
              <rect x="1" y="1" width="3.5" height="9" rx="1" stroke="currentColor" stroke-width="1"/>
              <rect x="6.5" y="1" width="3.5" height="9" rx="1" stroke="currentColor" stroke-width="1"/>
            </svg>
          </button>
        </div>
      </div>
      <div class="panel-body">
        {#if activeLayout === 'schedule'}
          <Stripboard {projectId} {colorVersion} {sceneVersion} on:sceneSelect={handleSceneSelectFromStrip} />
        {:else}
          <p class="placeholder">— {panelLabels[activeLayout] ?? activeLayout} —</p>
        {/if}
      </div>
    </div>

    {#if splitActive}
      <div class="divider"></div>
      <div class="panel">
        <div class="panel-header">
          <div class="dropdown-wrap">
            <button
              class="panel-selector"
              on:click|stopPropagation={() => showSecondDropdown = !showSecondDropdown}
            >
              <span class="panel-title">{panelLabels[secondPanel]}</span>
              <svg width="10" height="10" viewBox="0 0 10 10" fill="none">
                <path d="M2 4l3 3 3-3" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"/>
              </svg>
            </button>
            {#if showSecondDropdown}
              <div class="dropdown">
                {#each availableForSecond as option}
                  <button
                    class="dropdown-item"
                    class:active={secondPanel === option.id}
                    on:click={() => selectSecondPanel(option.id)}
                  >
                    {option.label}
                  </button>
                {/each}
              </div>
            {/if}
          </div>
        </div>
        <div class="panel-body">
          {#if secondPanel === 'schedule'}
            <Stripboard {projectId} {colorVersion} {sceneVersion} on:sceneSelect={handleSceneSelectFromStrip} />
          {:else if secondPanel === 'breakdown'}
            {#key selectedSceneId}
        <Breakdown {projectId} {selectedSceneId} on:sceneUpdated={handleSceneUpdated} />
        {/key}
          {:else}
            <p class="placeholder">— {panelLabels[secondPanel]} —</p>
          {/if}
        </div>
      </div>
    {/if}
  {/if}
</div>

<style>
  .container { flex: 1; display: flex; overflow: hidden; }
  .panel { flex: 1; display: flex; flex-direction: column; overflow: hidden; min-width: 0; }

  .panel-header {
    height: 36px;
    background: var(--bg-secondary);
    border-bottom: 0.5px solid var(--border-subtle);
    display: flex; align-items: center; justify-content: space-between;
    padding: 0 14px; flex-shrink: 0;
  }

  .panel-title { font-size: 11px; font-weight: 500; color: var(--text-secondary); }

  .panel-selector {
    display: flex; align-items: center; gap: 5px;
    padding: 3px 6px; border-radius: var(--radius-sm);
    border: 0.5px solid transparent; color: var(--text-secondary);
    transition: background 0.1s, border-color 0.1s;
  }
  .panel-selector:hover { background: var(--bg-tertiary); border-color: var(--border-subtle); }

  .dropdown-wrap { position: relative; }

  .dropdown {
    position: absolute; top: calc(100% + 4px); left: 0;
    background: var(--bg-primary); border: 0.5px solid var(--border-medium);
    border-radius: var(--radius-md); overflow: hidden; z-index: 50; min-width: 140px;
  }

  .dropdown-item {
    width: 100%; padding: 7px 12px; text-align: left;
    font-size: 12px; color: var(--text-primary); transition: background 0.1s;
  }
  .dropdown-item:hover { background: var(--bg-secondary); }
  .dropdown-item.active { font-weight: 500; }

  .panel-actions { display: flex; gap: 4px; }

  .layout-btn {
    width: 22px; height: 22px; border-radius: 4px;
    border: 0.5px solid var(--border-subtle);
    display: flex; align-items: center; justify-content: center;
    color: var(--text-tertiary); transition: background 0.1s, color 0.1s;
  }
  .layout-btn:hover { background: var(--bg-tertiary); color: var(--text-primary); }
  .layout-btn.active { background: var(--bg-tertiary); border-color: var(--border-medium); color: var(--text-primary); }

  .panel-body { flex: 1; overflow: hidden; }

  .placeholder { font-size: 12px; color: var(--text-tertiary); text-align: center; margin-top: 40px; }

  .divider {
    width: 0.5px; background: var(--border-subtle); flex-shrink: 0;
    cursor: col-resize; transition: background 0.1s;
  }
  .divider:hover { background: var(--border-medium); }
</style>
