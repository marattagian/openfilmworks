<script lang="ts">
  import { onMount } from 'svelte'
  import { goto } from '$app/navigation'
  import NewProjectModal from './NewProjectModal.svelte'

  type Project = {
    id: string
    title: string
    format: string
    shoot_start: string | null
    created_at: string
    updated_at: string
  }

  let projects: Project[] = []
  let loading = true
  let error = ''
  let showModal = false

  onMount(async () => {
    await loadProjects()
  })

  async function loadProjects() {
    try {
      const res = await fetch('http://localhost:8765/api/projects')
      if (!res.ok) throw new Error()
      projects = await res.json()
    } catch {
      error = 'No se pudo conectar al servidor'
    } finally {
      loading = false
    }
  }

  function handleCreated(e: CustomEvent) {
    projects = [e.detail, ...projects]
    showModal = false
    goto(`/project/${e.detail.id}`)
  }

  const formatLabels: Record<string, string> = {
    feature: 'Largometraje',
    short: 'Cortometraje',
    series: 'Serie',
  }
</script>

{#if showModal}
  <NewProjectModal on:close={() => showModal = false} on:created={handleCreated} />
{/if}

<div class="layout">
  <header>
    <div class="wordmark">Open Filmworks</div>
    <div class="header-actions">
      <button class="btn-ghost">Preferencias</button>
      <button class="btn-primary" on:click={() => showModal = true}>+ Nuevo proyecto</button>
    </div>
  </header>

  <main>
    {#if loading}
      <div class="state-center"><span class="muted">Cargando...</span></div>
    {:else if error}
      <div class="state-center"><span class="muted">{error}</span></div>
    {:else if projects.length === 0}
      <div class="state-center">
        <p class="empty-title">No hay proyectos todavía</p>
        <p class="muted">Creá tu primer proyecto para empezar</p>
        <button class="btn-primary" style="margin-top: 16px" on:click={() => showModal = true}>
          + Nuevo proyecto
        </button>
      </div>
    {:else}
      <div class="section-label">Proyectos recientes</div>
      <div class="grid">
        {#each projects as project}
          <div class="card" on:click={() => goto(`/project/${project.id}`)} role="button" tabindex="0">
            <div class="card-thumb"></div>
            <div class="card-body">
              <div class="card-title">{project.title}</div>
              <div class="card-meta">{formatLabels[project.format] ?? project.format}</div>
              <div class="card-pills">
                <span class="pill active" on:click|stopPropagation={() => goto(`/project/${project.id}`)}>Schedule</span>
                <span class="pill disabled">Budget</span>
                <span class="pill disabled">Reports</span>
              </div>
            </div>
          </div>
        {/each}
        <button class="card-new" on:click={() => showModal = true}>
          <span class="plus">+</span>
          <span class="muted">Nuevo proyecto</span>
        </button>
      </div>
    {/if}
  </main>
</div>

<style>
  .layout { min-height: 100vh; display: flex; flex-direction: column; }

  header {
    height: 52px;
    background: var(--bg-primary);
    border-bottom: 0.5px solid var(--border-subtle);
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 28px;
  }

  .wordmark { font-size: 13px; font-weight: 500; letter-spacing: 0.01em; }
  .header-actions { display: flex; gap: 8px; align-items: center; }

  .btn-ghost {
    padding: 6px 14px;
    border-radius: var(--radius-md);
    border: 0.5px solid var(--border-medium);
    color: var(--text-primary);
    font-size: 12px;
    font-weight: 500;
    transition: background 0.1s;
  }
  .btn-ghost:hover { background: var(--bg-secondary); }

  .btn-primary {
    padding: 6px 14px;
    border-radius: var(--radius-md);
    background: var(--text-primary);
    color: var(--bg-primary);
    font-size: 12px;
    font-weight: 500;
    transition: opacity 0.1s;
  }
  .btn-primary:hover { opacity: 0.82; }

  main { flex: 1; padding: 32px 28px; }

  .section-label {
    font-size: 11px;
    font-weight: 500;
    color: var(--text-tertiary);
    letter-spacing: 0.06em;
    text-transform: uppercase;
    margin-bottom: 16px;
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
    gap: 12px;
  }

  .card {
    background: var(--bg-primary);
    border: 0.5px solid var(--border-subtle);
    border-radius: var(--radius-lg);
    overflow: hidden;
    cursor: pointer;
    transition: border-color 0.15s;
  }
  .card:hover { border-color: var(--border-medium); }

  .card-thumb {
    height: 80px;
    background: var(--bg-secondary);
    border-bottom: 0.5px solid var(--border-subtle);
  }

  .card-body { padding: 12px 14px; }
  .card-title { font-size: 13px; font-weight: 500; margin-bottom: 2px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .card-meta { font-size: 11px; color: var(--text-tertiary); margin-bottom: 10px; }
  .card-pills { display: flex; gap: 5px; }

  .pill {
    font-size: 10px;
    font-weight: 500;
    padding: 3px 8px;
    border-radius: 99px;
    border: 0.5px solid var(--border-subtle);
    color: var(--text-secondary);
    cursor: pointer;
    transition: border-color 0.1s;
  }
  .pill.active { background: var(--text-primary); color: var(--bg-primary); border-color: transparent; }
  .pill.disabled { opacity: 0.4; cursor: default; pointer-events: none; }

  .card-new {
    border: 0.5px dashed var(--border-medium);
    border-radius: var(--radius-lg);
    min-height: 148px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    transition: border-color 0.15s, background 0.15s;
    color: var(--text-secondary);
    width: 100%;
  }
  .card-new:hover { border-color: var(--border-strong); background: var(--bg-secondary); }

  .plus { font-size: 20px; font-weight: 300; line-height: 1; color: var(--text-tertiary); }

  .state-center {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 60vh;
    gap: 6px;
    text-align: center;
  }

  .empty-title { font-size: 14px; font-weight: 500; }
  .muted { font-size: 12px; color: var(--text-secondary); }
</style>
