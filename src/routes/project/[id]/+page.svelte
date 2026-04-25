<script lang="ts">
  import { onMount } from 'svelte'
  import { page } from '$app/stores'
  import Sidebar from '$lib/project/Sidebar.svelte'
  import PanelContainer from '$lib/project/PanelContainer.svelte'

  type Project = {
    id: string
    title: string
    format: string
    shoot_start: string | null
  }

  let project: Project | null = null
  let error = ''
  let activeLayout = 'schedule'
  let splitActive = false
  let colorVersion = 0

  const formatLabels: Record<string, string> = {
    feature: 'Largometraje',
    short: 'Cortometraje',
    series: 'Serie',
  }

  onMount(async () => {
    try {
      const res = await fetch(`http://localhost:8765/api/projects/${$page.params.id}`)
      if (!res.ok) throw new Error()
      project = await res.json()
    } catch {
      error = 'No se pudo cargar el proyecto'
    }
  })

  function handleLayoutChange(e: CustomEvent<{ layout: string }>) {
    activeLayout = e.detail.layout
    splitActive = false
  }

  function handleSplitToggle() {
    splitActive = !splitActive
  }

  function handleColorsUpdated() {
    colorVersion++
  }
</script>

{#if error}
  <div class="error-state">{error}</div>
{:else if project}
  <div class="layout">
    <header>
      <div class="header-left">
        <a href="/" class="back-btn" aria-label="Volver">
          <svg width="10" height="10" viewBox="0 0 10 10" fill="none">
            <path d="M6 2L3 5l3 3" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
        </a>
        <span class="project-title">{project.title}</span>
        <span class="project-format">{formatLabels[project.format] ?? project.format}</span>
      </div>
      <div class="header-right">
        <button class="tbtn">Importar guión</button>
        <button class="tbtn">Exportar</button>
      </div>
    </header>

    <div class="body">
      <Sidebar
        {activeLayout}
        projectId={project.id}
        on:change={handleLayoutChange}
        on:updated={handleColorsUpdated}
      />
      <PanelContainer
        {activeLayout}
        {splitActive}
        projectId={project.id}
        {colorVersion}
        on:splitToggle={handleSplitToggle}
      />
    </div>
  </div>
{:else}
  <div class="error-state">Cargando...</div>
{/if}

<style>
  .layout { height: 100vh; display: flex; flex-direction: column; overflow: hidden; }

  header {
    height: 40px;
    background: var(--bg-primary);
    border-bottom: 0.5px solid var(--border-subtle);
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 16px;
    flex-shrink: 0;
  }

  .header-left { display: flex; align-items: center; gap: 10px; }
  .header-right { display: flex; gap: 6px; }

  .back-btn {
    width: 24px;
    height: 24px;
    border-radius: 6px;
    border: 0.5px solid var(--border-subtle);
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-secondary);
    text-decoration: none;
    transition: background 0.1s, color 0.1s;
  }
  .back-btn:hover { background: var(--bg-secondary); color: var(--text-primary); }

  .project-title { font-size: 12px; font-weight: 500; }
  .project-format { font-size: 11px; color: var(--text-tertiary); }

  .tbtn {
    font-size: 11px;
    padding: 4px 10px;
    border-radius: 6px;
    border: 0.5px solid var(--border-subtle);
    color: var(--text-secondary);
    transition: background 0.1s;
  }
  .tbtn:hover { background: var(--bg-secondary); }

  .body { display: flex; flex: 1; overflow: hidden; }

  .error-state {
    height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 13px;
    color: var(--text-tertiary);
  }
</style>
