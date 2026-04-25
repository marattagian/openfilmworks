<script lang="ts">
  import { createEventDispatcher } from 'svelte'
  import StripColorPopover from './StripColorPopover.svelte'

  export let activeLayout: string
  export let projectId: string

  const dispatch = createEventDispatcher()

  let showColorPopover = false

  const predefined = [
    {
      id: 'breakdown',
      label: 'Breakdown',
      icon: `<svg width="15" height="15" viewBox="0 0 15 15" fill="none">
        <rect x="2" y="2" width="5" height="11" rx="1.5" fill="currentColor" opacity=".4"/>
        <rect x="9" y="2" width="4" height="7" rx="1.5" fill="currentColor"/>
      </svg>`,
    },
    {
      id: 'schedule',
      label: 'Stripboard',
      icon: `<svg width="15" height="15" viewBox="0 0 15 15" fill="none">
        <rect x="2" y="2" width="11" height="3" rx="1" fill="currentColor"/>
        <rect x="2" y="7" width="11" height="3" rx="1" fill="currentColor" opacity=".5"/>
        <rect x="2" y="12" width="7" height="2" rx="1" fill="currentColor" opacity=".3"/>
      </svg>`,
    },
    {
      id: 'oneliner',
      label: 'One-liner',
      icon: `<svg width="15" height="15" viewBox="0 0 15 15" fill="none">
        <rect x="2" y="2" width="2.5" height="11" rx="1" fill="currentColor" opacity=".4"/>
        <rect x="6" y="2" width="2.5" height="8" rx="1" fill="currentColor"/>
        <rect x="10" y="2" width="2.5" height="6" rx="1" fill="currentColor" opacity=".6"/>
      </svg>`,
    },
  ]

  function setLayout(id: string) {
    dispatch('change', { layout: id })
  }
</script>

<nav class="sidebar">
  <div class="section">
    {#each predefined as item}
      <button
        class="sib-btn"
        class:active={activeLayout === item.id}
        on:click={() => setLayout(item.id)}
        aria-label={item.label}
      >
        {@html item.icon}
        <span class="tooltip">{item.label}</span>
      </button>
    {/each}
  </div>

  <div class="divider"></div>

  <div class="section">
    <button class="sib-btn" aria-label="Nueva vista personalizada">
      <svg width="15" height="15" viewBox="0 0 15 15" fill="none">
        <circle cx="7.5" cy="7.5" r="5" stroke="currentColor" stroke-width="1.2" stroke-dasharray="2 2"/>
        <path d="M7.5 5v5M5 7.5h5" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/>
      </svg>
      <span class="tooltip">Nueva vista</span>
    </button>
  </div>

  <div class="section bottom">
    <button
      class="sib-btn color-btn"
      class:active={showColorPopover}
      on:click|stopPropagation={() => showColorPopover = !showColorPopover}
      aria-label="Colores de tira"
    >
      <svg width="15" height="15" viewBox="0 0 15 15" fill="none">
        <circle cx="5" cy="5" r="2" fill="currentColor" opacity=".4"/>
        <circle cx="10" cy="5" r="2" fill="currentColor"/>
        <circle cx="5" cy="10" r="2" fill="currentColor" opacity=".7"/>
        <circle cx="10" cy="10" r="2" fill="currentColor" opacity=".5"/>
      </svg>
      <span class="tooltip">Colores de tira</span>
    </button>
  </div>

  {#if showColorPopover}
    <StripColorPopover
      {projectId}
      on:close={() => showColorPopover = false}
      on:updated
    />
  {/if}
</nav>

<style>
  .sidebar {
    width: 44px;
    background: var(--bg-primary);
    border-right: 0.5px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 8px 0;
    gap: 2px;
    flex-shrink: 0;
    position: relative;
  }

  .section {
    width: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;
    padding: 0 6px;
  }

  .section.bottom {
    margin-top: auto;
  }

  .divider {
    width: 24px;
    height: 0.5px;
    background: var(--border-subtle);
    margin: 6px 0;
  }

  .sib-btn {
    width: 32px;
    height: 32px;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-tertiary);
    position: relative;
    transition: background 0.1s, color 0.1s;
  }
  .sib-btn:hover { background: var(--bg-secondary); color: var(--text-primary); }
  .sib-btn.active { background: var(--bg-secondary); color: var(--text-primary); }
  .sib-btn.active::before {
    content: '';
    position: absolute;
    left: -6px;
    top: 50%;
    transform: translateY(-50%);
    width: 2px;
    height: 16px;
    background: var(--text-primary);
    border-radius: 0 2px 2px 0;
  }

  .tooltip {
    position: absolute;
    left: 38px;
    top: 50%;
    transform: translateY(-50%);
    background: var(--bg-primary);
    border: 0.5px solid var(--border-medium);
    border-radius: 6px;
    padding: 4px 8px;
    font-size: 11px;
    font-weight: 500;
    color: var(--text-primary);
    white-space: nowrap;
    pointer-events: none;
    opacity: 0;
    transition: opacity 0.1s;
    z-index: 50;
  }
  .sib-btn:hover .tooltip { opacity: 1; }
</style>
