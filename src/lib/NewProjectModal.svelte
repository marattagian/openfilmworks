<script lang="ts">
  import { createEventDispatcher } from 'svelte'

  const dispatch = createEventDispatcher()

  let title = ''
  let format = 'feature'
  let shoot_start = ''
  let loading = false
  let error = ''

  async function handleSubmit() {
    if (!title.trim()) { error = 'El título es obligatorio'; return }
    loading = true
    error = ''
    try {
      const res = await fetch('http://localhost:8765/api/projects', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          title: title.trim(),
          format,
          shoot_start: shoot_start || null,
        }),
      })
      if (!res.ok) throw new Error()
      const project = await res.json()
      dispatch('created', project)
    } catch {
      error = 'No se pudo crear el proyecto'
    } finally {
      loading = false
    }
  }

  function handleBackdrop(e: MouseEvent) {
    if (e.target === e.currentTarget) dispatch('close')
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') dispatch('close')
  }
</script>

<svelte:window on:keydown={handleKeydown} />

<div class="backdrop" on:click={handleBackdrop} role="dialog" aria-modal="true">
  <div class="modal">
    <div class="modal-header">
      <span class="modal-title">Nuevo proyecto</span>
      <button class="close-btn" on:click={() => dispatch('close')}>
        <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
          <path d="M2 2l10 10M12 2L2 12" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/>
        </svg>
      </button>
    </div>

    <div class="modal-body">
      <div class="field">
        <label for="title">Título</label>
        <input
          id="title"
          type="text"
          bind:value={title}
          placeholder="Ej: El último verano"
          autofocus
        />
      </div>

      <div class="field">
        <label for="format">Formato</label>
        <div class="segment" role="group">
          {#each [['feature','Largometraje'],['short','Cortometraje'],['series','Serie']] as [val, label]}
            <button
              class="seg-btn"
              class:active={format === val}
              on:click={() => format = val}
            >{label}</button>
          {/each}
        </div>
      </div>

      <div class="field">
        <label for="shoot_start">Inicio de rodaje <span class="optional">— opcional</span></label>
        <input
          id="shoot_start"
          type="date"
          bind:value={shoot_start}
        />
      </div>

      {#if error}
        <p class="error">{error}</p>
      {/if}
    </div>

    <div class="modal-footer">
      <button class="btn-ghost" on:click={() => dispatch('close')}>Cancelar</button>
      <button class="btn-primary" on:click={handleSubmit} disabled={loading}>
        {loading ? 'Creando...' : 'Crear proyecto'}
      </button>
    </div>
  </div>
</div>

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0,0,0,0.35);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 100;
  }

  .modal {
    background: var(--bg-primary);
    border: 0.5px solid var(--border-medium);
    border-radius: var(--radius-lg);
    width: 100%;
    max-width: 420px;
    overflow: hidden;
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px 20px;
    border-bottom: 0.5px solid var(--border-subtle);
  }

  .modal-title {
    font-size: 13px;
    font-weight: 500;
  }

  .close-btn {
    width: 24px;
    height: 24px;
    border-radius: var(--radius-sm);
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-tertiary);
    transition: background 0.1s, color 0.1s;
  }
  .close-btn:hover { background: var(--bg-secondary); color: var(--text-primary); }

  .modal-body {
    padding: 20px;
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  label {
    font-size: 12px;
    font-weight: 500;
    color: var(--text-secondary);
  }

  .optional {
    font-weight: 400;
    color: var(--text-tertiary);
  }

  input[type="text"],
  input[type="date"] {
    height: 36px;
    padding: 0 12px;
    border-radius: var(--radius-md);
    border: 0.5px solid var(--border-medium);
    background: var(--bg-primary);
    color: var(--text-primary);
    font-size: 13px;
    font-family: inherit;
    width: 100%;
    transition: border-color 0.1s;
    outline: none;
  }
  input:focus { border-color: var(--border-strong); }
  input::placeholder { color: var(--text-tertiary); }

  .segment {
    display: flex;
    border: 0.5px solid var(--border-medium);
    border-radius: var(--radius-md);
    overflow: hidden;
  }

  .seg-btn {
    flex: 1;
    height: 34px;
    font-size: 12px;
    font-weight: 500;
    color: var(--text-secondary);
    border-right: 0.5px solid var(--border-medium);
    transition: background 0.1s, color 0.1s;
  }
  .seg-btn:last-child { border-right: none; }
  .seg-btn:hover { background: var(--bg-secondary); }
  .seg-btn.active {
    background: var(--text-primary);
    color: var(--bg-primary);
  }

  .modal-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding: 14px 20px;
    border-top: 0.5px solid var(--border-subtle);
  }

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
  .btn-primary:hover:not(:disabled) { opacity: 0.82; }
  .btn-primary:disabled { opacity: 0.4; cursor: default; }

  .error {
    font-size: 12px;
    color: var(--color-text-danger, #c0392b);
  }
</style>
