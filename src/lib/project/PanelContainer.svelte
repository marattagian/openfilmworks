<script lang="ts">
  import { createEventDispatcher } from 'svelte'

  export let activeLayout: string
  export let splitActive: boolean
  export let projectId: string

  const dispatch = createEventDispatcher()

  const panelLabels: Record<string, string> = {
    breakdown: 'Breakdown',
    schedule: 'Stripboard',
    oneliner: 'One-liner',
  }

  function toggleSplit() {
    dispatch('splitToggle')
  }
</script>

<div class="container">
  <div class="panel">
    <div class="panel-header">
      <span class="panel-title">{panelLabels[activeLayout] ?? activeLayout}</span>
      <div class="panel-actions">
        <button
          class="layout-btn"
          class:active={!splitActive}
          on:click={() => splitActive && toggleSplit()}
          aria-label="Panel único"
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
          aria-label="Split"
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
      <p class="placeholder">— {panelLabels[activeLayout] ?? activeLayout} —</p>
    </div>
  </div>

  {#if splitActive}
    <div class="divider"></div>
    <div class="panel">
      <div class="panel-header">
        <span class="panel-title">Breakdown</span>
      </div>
      <div class="panel-body">
        <p class="placeholder">— Breakdown —</p>
      </div>
    </div>
  {/if}
</div>

<style>
  .container {
    flex: 1;
    display: flex;
    overflow: hidden;
  }

  .panel {
    flex: 1;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    min-width: 0;
  }

  .panel-header {
    height: 36px;
    background: var(--bg-secondary);
    border-bottom: 0.5px solid var(--border-subtle);
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 14px;
    flex-shrink: 0;
  }

  .panel-title {
    font-size: 11px;
    font-weight: 500;
    color: var(--text-secondary);
  }

  .panel-actions { display: flex; gap: 4px; }

  .layout-btn {
    width: 22px;
    height: 22px;
    border-radius: 4px;
    border: 0.5px solid var(--border-subtle);
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-tertiary);
    transition: background 0.1s, color 0.1s;
  }
  .layout-btn:hover { background: var(--bg-tertiary); color: var(--text-primary); }
  .layout-btn.active { background: var(--bg-tertiary); border-color: var(--border-medium); color: var(--text-primary); }

  .panel-body {
    flex: 1;
    overflow: auto;
    padding: 16px;
  }

  .placeholder {
    font-size: 12px;
    color: var(--text-tertiary);
    text-align: center;
    margin-top: 40px;
  }

  .divider {
    width: 0.5px;
    background: var(--border-subtle);
    flex-shrink: 0;
    cursor: col-resize;
    transition: background 0.1s;
  }
  .divider:hover { background: var(--border-medium); }
</style>
