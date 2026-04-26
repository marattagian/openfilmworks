<script lang="ts">
  import { createEventDispatcher } from 'svelte'

  const dispatch = createEventDispatcher()

  let title = ''
  let format = 'feature'
  let shoot_start = ''
  let scriptFile: File | null = null
  let loading = false
  let error = ''

  const formatLabels = [
    { value: 'feature', label: 'Largometraje' },
    { value: 'short', label: 'Cortometraje' },
    { value: 'series', label: 'Serie' },
  ]

  function handleFileChange(e: Event) {
    const input = e.target as HTMLInputElement
    const file = input.files?.[0]
    if (!file) return
    scriptFile = file

    // Pre-populamos el título desde el nombre del archivo
    if (!title.trim()) {
      const name = file.name
        .replace(/\.(fdx|fountain|pdf)$/i, '')
        .replace(/[_-]/g, ' ')
        .replace(/\b\w/g, c => c.toUpperCase())
      title = name
    }
  }

  function clearScript() {
    scriptFile = null
    const input = document.getElementById('script-input') as HTMLInputElement
    if (input) input.value = ''
  }

  async function handleSubmit() {
    if (!title.trim()) { error = 'El título es obligatorio'; return }
    loading = true
    error = ''

    try {
      let res: Response

      if (scriptFile) {
        const form = new FormData()
        form.append('title', title.trim())
        form.append('format', format)
        if (shoot_start) form.append('shoot_start', shoot_start)
        form.append('script', scriptFile)
        res = await fetch('http://localhost:8765/api/projects', {
          method: 'POST',
          body: form,
        })
      } else {
        res = await fetch('http://localhost:8765/api/projects', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            title: title.trim(),
            format,
            shoot_start: shoot_start || null,
          }),
        })
      }

      if (!res.ok) throw new Error()
      const project = await res.json()
      dispatch('created', project)
    } catch {
      error = 'No se pudo crear el proyecto'
    } finally {
      loading = false
    }
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') dispatch('close')
  }

  function handleBackdrop(e: MouseEvent) {
    if (e.target === e.currentTarget) dispatch('close')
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

      <!-- Guión -->
      <div class="field">
        <label>Guión <span class="optional">— opcional</span></label>
        {#if scriptFile}
          <div class="file-pill">
            <svg width="12" height="12" viewBox="0 0 12 12" fill="none">
              <path d="M3 1h4.5L10 3.5V11H3V1z" stroke="currentColor" stroke-width="1" stroke-linejoin="round"/>
              <path d="M7 1v3h3" stroke="currentColor" stroke-width="1" stroke-linejoin="round"/>
            </svg>
            <span class="file-name">{scriptFile.name}</span>
            <button class="file-clear" on:click={clearScript}>
              <svg width="10" height="10" viewBox="0 0 10 10" fill="none">
                <path d="M2 2l6 6M8 2L2 8" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/>
              </svg>
            </button>
          </div>
        {:else}
          <label class="file-drop" for="script-input">
            <svg width="16" height="16" viewBox="0 0 16 16" fill="none">
              <path d="M8 2v8M5 7l3 3 3-3" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"/>
              <path d="M2 12h12" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/>
            </svg>
            <span>Arrastrá o clickeá para importar</span>
            <span class="file-formats">FDX · Fountain · PDF</span>
          </label>
          <input
            id="script-input"
            type="file"
            accept=".fdx,.fountain,.pdf"
            on:change={handleFileChange}
            class="file-input-hidden"
          />
        {/if}
      </div>

      <!-- Título -->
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

      <!-- Formato -->
      <div class="field">
        <label>Formato</label>
        <div class="segment" role="group">
          {#each formatLabels as f}
            <button
              class="seg-btn"
              class:active={format === f.value}
              on:click={() => format = f.value}
            >{f.label}</button>
          {/each}
        </div>
      </div>

      <!-- Fecha -->
      <div class="field">
        <label for="shoot_start">Inicio de rodaje <span class="optional">— opcional</span></label>
        <input id="shoot_start" type="date" bind:value={shoot_start} />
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
    max-width: 440px;
    overflow: hidden;
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px 20px;
    border-bottom: 0.5px solid var(--border-subtle);
  }

  .modal-title { font-size: 13px; font-weight: 500; }

  .close-btn {
    width: 24px; height: 24px;
    border-radius: var(--radius-sm);
    display: flex; align-items: center; justify-content: center;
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

  .field { display: flex; flex-direction: column; gap: 6px; }

  label { font-size: 12px; font-weight: 500; color: var(--text-secondary); }
  .optional { font-weight: 400; color: var(--text-tertiary); }

  input[type="text"], input[type="date"] {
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

  .file-drop {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 4px;
    height: 80px;
    border: 0.5px dashed var(--border-medium);
    border-radius: var(--radius-md);
    color: var(--text-tertiary);
    font-size: 12px;
    cursor: pointer;
    transition: border-color 0.15s, background 0.15s, color 0.15s;
    font-weight: normal;
  }
  .file-drop:hover {
    border-color: var(--border-strong);
    background: var(--bg-secondary);
    color: var(--text-secondary);
  }

  .file-formats { font-size: 10px; color: var(--text-tertiary); letter-spacing: 0.04em; }

  .file-input-hidden { display: none; }

  .file-pill {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
    border-radius: var(--radius-md);
    border: 0.5px solid var(--border-medium);
    background: var(--bg-secondary);
    color: var(--text-secondary);
  }

  .file-name {
    flex: 1;
    font-size: 12px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .file-clear {
    width: 18px; height: 18px;
    border-radius: 4px;
    display: flex; align-items: center; justify-content: center;
    color: var(--text-tertiary);
    flex-shrink: 0;
    transition: background 0.1s, color 0.1s;
  }
  .file-clear:hover { background: var(--bg-tertiary); color: var(--text-primary); }

  .segment {
    display: flex;
    border: 0.5px solid var(--border-medium);
    border-radius: var(--radius-md);
    overflow: hidden;
  }

  .seg-btn {
    flex: 1; height: 34px;
    font-size: 12px; font-weight: 500;
    color: var(--text-secondary);
    border-right: 0.5px solid var(--border-medium);
    transition: background 0.1s, color 0.1s;
  }
  .seg-btn:last-child { border-right: none; }
  .seg-btn:hover { background: var(--bg-secondary); }
  .seg-btn.active { background: var(--text-primary); color: var(--bg-primary); }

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
    font-size: 12px; font-weight: 500;
    transition: background 0.1s;
  }
  .btn-ghost:hover { background: var(--bg-secondary); }

  .btn-primary {
    padding: 6px 14px;
    border-radius: var(--radius-md);
    background: var(--text-primary);
    color: var(--bg-primary);
    font-size: 12px; font-weight: 500;
    transition: opacity 0.1s;
  }
  .btn-primary:hover:not(:disabled) { opacity: 0.82; }
  .btn-primary:disabled { opacity: 0.4; cursor: default; }

  .error { font-size: 12px; color: #c0392b; }
</style>
