<script lang="ts">
  import { createEventDispatcher } from 'svelte'

  export let projectId: string
  export let hasExistingMoments: boolean

  const dispatch = createEventDispatcher()

  let scriptFile: File | null = null
  let replaceMoments = false
  let loading = false
  let error = ''
  let step: 'pick' | 'confirm' = 'pick'

  function handleFileChange(e: Event) {
    const input = e.target as HTMLInputElement
    scriptFile = input.files?.[0] ?? null
  }

  function handleNext() {
    if (!scriptFile) { error = 'Seleccioná un archivo'; return }
    const ext = scriptFile.name.split('.').pop()?.toLowerCase()
    if (ext === 'pdf') {
      // PDF no reemplaza momentos nunca
      submit(false)
      return
    }
    if (hasExistingMoments) {
      step = 'confirm'
    } else {
      submit(false)
    }
  }

  async function submit(replace: boolean) {
    if (!scriptFile) return
    loading = true
    error = ''
    try {
      const form = new FormData()
      form.append('script', scriptFile)
      form.append('replace_moments', replace ? 'true' : 'false')

      const res = await fetch(`http://localhost:8765/api/projects/${projectId}/script`, {
        method: 'PUT',
        body: form,
      })
      if (!res.ok) throw new Error()
      const result = await res.json()
      dispatch('imported', result)
    } catch {
      error = 'No se pudo importar el guión'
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
      <span class="modal-title">Importar guión</span>
      <button class="close-btn" on:click={() => dispatch('close')}>
        <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
          <path d="M2 2l10 10M12 2L2 12" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/>
        </svg>
      </button>
    </div>

    <div class="modal-body">
      {#if step === 'pick'}
        <div class="field">
          {#if scriptFile}
            <div class="file-pill">
              <svg width="12" height="12" viewBox="0 0 12 12" fill="none">
                <path d="M3 1h4.5L10 3.5V11H3V1z" stroke="currentColor" stroke-width="1" stroke-linejoin="round"/>
                <path d="M7 1v3h3" stroke="currentColor" stroke-width="1" stroke-linejoin="round"/>
              </svg>
              <span class="file-name">{scriptFile.name}</span>
              <button class="file-clear" on:click={() => scriptFile = null}>
                <svg width="10" height="10" viewBox="0 0 10 10" fill="none">
                  <path d="M2 2l6 6M8 2L2 8" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/>
                </svg>
              </button>
            </div>
          {:else}
            <label class="file-drop" for="reimport-input">
              <svg width="16" height="16" viewBox="0 0 16 16" fill="none">
                <path d="M8 2v8M5 7l3 3 3-3" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"/>
                <path d="M2 12h12" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/>
              </svg>
              <span>Arrastrá o clickeá para importar</span>
              <span class="file-formats">FDX · Fountain · PDF</span>
            </label>
            <input
              id="reimport-input"
              type="file"
              accept=".fdx,.fountain,.pdf"
              on:change={handleFileChange}
              class="file-input-hidden"
            />
          {/if}
        </div>
        {#if error}<p class="error">{error}</p>{/if}

      {:else}
        <div class="confirm-body">
          <p class="confirm-text">
            Este proyecto ya tiene momentos del día configurados. ¿Querés reemplazarlos por los que aparecen en el guión importado?
          </p>
          <div class="confirm-options">
            <button
              class="option-btn"
              class:selected={replaceMoments === true}
              on:click={() => replaceMoments = true}
            >
              <div class="option-icon">
                <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                  <path d="M2 7l4 4 6-6" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/>
                </svg>
              </div>
              <div>
                <div class="option-title">Reemplazar momentos</div>
                <div class="option-desc">Se eliminan los actuales y se usan los del guión</div>
              </div>
            </button>
            <button
              class="option-btn"
              class:selected={replaceMoments === false}
              on:click={() => replaceMoments = false}
            >
              <div class="option-icon">
                <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                  <path d="M7 2v10M2 7h10" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/>
                </svg>
              </div>
              <div>
                <div class="option-title">Mantener momentos</div>
                <div class="option-desc">Se agregan los nuevos sin tocar los existentes</div>
              </div>
            </button>
          </div>
        </div>
        {#if error}<p class="error">{error}</p>{/if}
      {/if}
    </div>

    <div class="modal-footer">
      {#if step === 'confirm'}
        <button class="btn-ghost" on:click={() => step = 'pick'}>Atrás</button>
      {:else}
        <button class="btn-ghost" on:click={() => dispatch('close')}>Cancelar</button>
      {/if}
      {#if step === 'pick'}
        <button class="btn-primary" on:click={handleNext} disabled={!scriptFile}>
          Continuar
        </button>
      {:else}
        <button class="btn-primary" on:click={() => submit(replaceMoments)} disabled={loading}>
          {loading ? 'Importando...' : 'Importar'}
        </button>
      {/if}
    </div>
  </div>
</div>

<style>
  .backdrop {
    position: fixed; inset: 0;
    background: rgba(0,0,0,0.35);
    display: flex; align-items: center; justify-content: center;
    z-index: 100;
  }

  .modal {
    background: var(--bg-primary);
    border: 0.5px solid var(--border-medium);
    border-radius: var(--radius-lg);
    width: 100%; max-width: 420px;
    overflow: hidden;
  }

  .modal-header {
    display: flex; align-items: center; justify-content: space-between;
    padding: 16px 20px;
    border-bottom: 0.5px solid var(--border-subtle);
  }
  .modal-title { font-size: 13px; font-weight: 500; }

  .close-btn {
    width: 24px; height: 24px; border-radius: var(--radius-sm);
    display: flex; align-items: center; justify-content: center;
    color: var(--text-tertiary); transition: background 0.1s, color 0.1s;
  }
  .close-btn:hover { background: var(--bg-secondary); color: var(--text-primary); }

  .modal-body { padding: 20px; }

  .field { display: flex; flex-direction: column; gap: 6px; }

  .file-drop {
    display: flex; flex-direction: column; align-items: center; justify-content: center;
    gap: 4px; height: 100px;
    border: 0.5px dashed var(--border-medium);
    border-radius: var(--radius-md);
    color: var(--text-tertiary); font-size: 12px;
    cursor: pointer; transition: border-color 0.15s, background 0.15s, color 0.15s;
  }
  .file-drop:hover { border-color: var(--border-strong); background: var(--bg-secondary); color: var(--text-secondary); }
  .file-formats { font-size: 10px; color: var(--text-tertiary); letter-spacing: 0.04em; }
  .file-input-hidden { display: none; }

  .file-pill {
    display: flex; align-items: center; gap: 8px;
    padding: 8px 12px;
    border-radius: var(--radius-md);
    border: 0.5px solid var(--border-medium);
    background: var(--bg-secondary);
    color: var(--text-secondary);
  }
  .file-name { flex: 1; font-size: 12px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .file-clear {
    width: 18px; height: 18px; border-radius: 4px;
    display: flex; align-items: center; justify-content: center;
    color: var(--text-tertiary); flex-shrink: 0;
    transition: background 0.1s, color 0.1s;
  }
  .file-clear:hover { background: var(--bg-tertiary); color: var(--text-primary); }

  .confirm-body { display: flex; flex-direction: column; gap: 14px; }
  .confirm-text { font-size: 13px; color: var(--text-secondary); line-height: 1.5; }

  .confirm-options { display: flex; flex-direction: column; gap: 8px; }

  .option-btn {
    display: flex; align-items: center; gap: 12px;
    padding: 12px;
    border-radius: var(--radius-md);
    border: 0.5px solid var(--border-subtle);
    background: var(--bg-secondary);
    text-align: left;
    transition: border-color 0.1s, background 0.1s;
    width: 100%;
  }
  .option-btn:hover { border-color: var(--border-medium); }
  .option-btn.selected { border-color: var(--text-primary); background: var(--bg-primary); }

  .option-icon {
    width: 28px; height: 28px; border-radius: 6px;
    border: 0.5px solid var(--border-medium);
    display: flex; align-items: center; justify-content: center;
    color: var(--text-secondary); flex-shrink: 0;
  }
  .option-title { font-size: 12px; font-weight: 500; color: var(--text-primary); margin-bottom: 2px; }
  .option-desc { font-size: 11px; color: var(--text-tertiary); }

  .modal-footer {
    display: flex; justify-content: flex-end; gap: 8px;
    padding: 14px 20px;
    border-top: 0.5px solid var(--border-subtle);
  }

  .btn-ghost {
    padding: 6px 14px; border-radius: var(--radius-md);
    border: 0.5px solid var(--border-medium);
    color: var(--text-primary); font-size: 12px; font-weight: 500;
    transition: background 0.1s;
  }
  .btn-ghost:hover { background: var(--bg-secondary); }

  .btn-primary {
    padding: 6px 14px; border-radius: var(--radius-md);
    background: var(--text-primary); color: var(--bg-primary);
    font-size: 12px; font-weight: 500; transition: opacity 0.1s;
  }
  .btn-primary:hover:not(:disabled) { opacity: 0.82; }
  .btn-primary:disabled { opacity: 0.4; cursor: default; }

  .error { font-size: 12px; color: #c0392b; margin-top: 8px; }
</style>
