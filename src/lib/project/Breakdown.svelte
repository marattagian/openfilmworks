<script lang="ts">
  import { onMount, beforeUpdate, createEventDispatcher } from 'svelte'

  export let projectId: string
  export let selectedSceneId: string | null = null

  const dispatch = createEventDispatcher()

  type SceneDetail = {
    id: string; scene_number: string; pages: number; synopsis: string | null
    set_id: string; set_name: string | null; int_ext: string | null
    location_id: string | null; location_name: string | null
    day_moment_id: string | null; day_moment: string | null
    flags: string; script_order: number
  }
  type SceneSummary = { id: string; scene_number: string; set_name: string | null; int_ext: string | null }
  type Character = { id: string; name: string }
  type Location = { id: string; name: string }
  type DayMoment = { id: string; name: string }
  type Set = { id: string; name: string; int_ext: string; location_id: string | null }
  type Category = { id: string; name: string; color: string }
  type Element = { id: string; name: string; category_id: string; notes: string | null }
  type SceneElement = {
    scene_id: string; element_id: string; element_name: string
    category_id: string; category_name: string; category_color: string; notes: string | null
  }

  let scene: SceneDetail | null = null
  let isNewScene = false
  let allScenes: SceneSummary[] = []
  let allCharacters: Character[] = []
  let sceneCharacters: string[] = []
  let locations: Location[] = []
  let dayMoments: DayMoment[] = []
  let sets: Set[] = []
  let categories: Category[] = []
  let allElements: Element[] = []
  let sceneElements: SceneElement[] = []

  let loading = true
  let saving = false
  let dirty = false
  let showSceneDropdown = false
  let creatingScene = false
  let lastLoadedId: string | null = null
  let prevSelectedSceneId: string | null = null

  let formSceneNumber = ''
  let formSetId = ''
  let formIntExt = 'INT'
  let formLocationId = ''
  let formDayMomentId = ''
  let formPages = 0.125
  let formSynopsis = ''

  let newElementCategoryId = ''
  let newElementName = ''
  let addingElement = false
  let newLocationName = ''
  let addingLocation = false

  onMount(async () => {
    await loadProjectData()
    if (selectedSceneId) {
      lastLoadedId = selectedSceneId
      isNewScene = false
      await loadScene(selectedSceneId)
    }
  })

  $: if (selectedSceneId !== lastLoadedId) {
    if (selectedSceneId && !loading) {
      lastLoadedId = selectedSceneId
      isNewScene = false
      loadScene(selectedSceneId)
    } else if (!selectedSceneId) {
      lastLoadedId = null
    }
  }

  $: currentIndex = allScenes.findIndex(s => s.id === selectedSceneId)
  $: prevScene = currentIndex > 0 ? allScenes[currentIndex - 1] : null
  $: nextScene = currentIndex < allScenes.length - 1 ? allScenes[currentIndex + 1] : null

  async function loadProjectData() {
    try {
      const [scenesRes, charsRes, locsRes, momentsRes, setsRes, catsRes, elemsRes] = await Promise.all([
        fetch(`http://localhost:8765/api/projects/${projectId}/scenes/details`),
        fetch(`http://localhost:8765/api/projects/${projectId}/characters`),
        fetch(`http://localhost:8765/api/projects/${projectId}/locations`),
        fetch(`http://localhost:8765/api/projects/${projectId}/day-moments`),
        fetch(`http://localhost:8765/api/projects/${projectId}/sets`),
        fetch(`http://localhost:8765/api/projects/${projectId}/categories`),
        fetch(`http://localhost:8765/api/projects/${projectId}/elements`),
      ])
      allScenes = (await scenesRes.json()) ?? []
      allCharacters = (await charsRes.json()) ?? []
      locations = (await locsRes.json()) ?? []
      dayMoments = (await momentsRes.json()) ?? []
      sets = (await setsRes.json()) ?? []
      categories = (await catsRes.json()) ?? []
      allElements = (await elemsRes.json()) ?? []
    } finally {
      loading = false
    }
  }

  async function loadScene(id: string) {
    try {
      const [sceneRes, charsRes, elemsRes] = await Promise.all([
        fetch(`http://localhost:8765/api/projects/${projectId}/scenes/${id}/breakdown`),
        fetch(`http://localhost:8765/api/projects/${projectId}/scenes/${id}/characters`),
        fetch(`http://localhost:8765/api/projects/${projectId}/scenes/${id}/elements`),
      ])
      const sceneData = await sceneRes.json()
      const chars = (await charsRes.json()) ?? []
      const elems = (await elemsRes.json()) ?? []

      scene = sceneData
      sceneCharacters = chars.map((c: Character) => c.id)
      sceneElements = elems

      formSceneNumber = sceneData.scene_number ?? ''
      formSetId = sceneData.set_id ?? ''
      formIntExt = sceneData.int_ext ?? 'INT'
      formLocationId = sceneData.location_id ?? ''
      formDayMomentId = sceneData.day_moment_id ?? ''
      formPages = sceneData.pages ?? 0.125
      formSynopsis = sceneData.synopsis ?? ''
      dirty = false
    } catch (e) {
      console.error('loadScene error', e)
    }
  }

  function startNewScene() {
    isNewScene = true
    scene = null
    selectedSceneId = null
    lastLoadedId = null
    formSceneNumber = ''
    formSetId = ''
    formIntExt = 'INT'
    formLocationId = ''
    formDayMomentId = ''
    formPages = 0.125
    formSynopsis = ''
    sceneCharacters = []
    sceneElements = []
    dirty = false
  }

  function navigateTo(id: string) {
    lastLoadedId = null
    selectedSceneId = id
    isNewScene = false
    dispatch('sceneSelect', { sceneId: id })
    showSceneDropdown = false
  }

  async function saveScene() {
    if (!scene || isNewScene) return
    saving = true
    try {
      await fetch(`http://localhost:8765/api/projects/${projectId}/scenes/${scene.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          scene_number: formSceneNumber,
          set_id: formSetId,
          day_moment_id: formDayMomentId || null,
          pages: formPages,
          synopsis: formSynopsis || null,
          flags: scene.flags,
        }),
      })
      dirty = false
      allScenes = allScenes.map(s => s.id === scene!.id ? { ...s, scene_number: formSceneNumber } : s)
      await loadScene(scene.id)
      dispatch('sceneUpdated')
    } finally {
      saving = false
    }
  }

  async function createScene() {
    if (!formSceneNumber.trim() || !formSetId) return
    creatingScene = true
    try {
      const res = await fetch(`http://localhost:8765/api/projects/${projectId}/scenes`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          scene_number: formSceneNumber.trim(),
          set_id: formSetId,
          day_moment_id: formDayMomentId || null,
          pages: formPages,
          synopsis: formSynopsis || null,
          flags: '{}',
        }),
      })
      const newScene = await res.json()
      await loadProjectData()
      dispatch('sceneUpdated')
      navigateTo(newScene.id)
    } finally {
      creatingScene = false
    }
  }

  async function createSet() {
    const name = prompt('Nombre del set (espacio ficcional):')
    if (!name) return
    const res = await fetch(`http://localhost:8765/api/projects/${projectId}/sets`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: name.trim(), int_ext: formIntExt }),
    })
    const newSet = await res.json()
    sets = [...sets, newSet]
    formSetId = newSet.id
  }

  async function toggleCharacter(charId: string) {
    if (!scene) return
    const has = sceneCharacters.includes(charId)
    if (has) {
      await fetch(`http://localhost:8765/api/projects/${projectId}/scenes/${scene.id}/characters/${charId}`, { method: 'DELETE' })
      sceneCharacters = sceneCharacters.filter(id => id !== charId)
    } else {
      await fetch(`http://localhost:8765/api/projects/${projectId}/scenes/${scene.id}/characters`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ character_id: charId }),
      })
      sceneCharacters = [...sceneCharacters, charId]
    }
    dispatch('sceneUpdated')
  }

  async function toggleElement(elemId: string) {
    if (!scene) return
    const has = sceneElements.find(e => e.element_id === elemId)
    if (has) {
      await fetch(`http://localhost:8765/api/projects/${projectId}/scenes/${scene.id}/elements/${elemId}`, { method: 'DELETE' })
      sceneElements = sceneElements.filter(e => e.element_id !== elemId)
    } else {
      await fetch(`http://localhost:8765/api/projects/${projectId}/scenes/${scene.id}/elements`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ element_id: elemId }),
      })
      await loadScene(scene.id)
    }
  }

  async function createElementAndAdd() {
    if (!newElementName.trim() || !newElementCategoryId || !scene) return
    const res = await fetch(`http://localhost:8765/api/projects/${projectId}/elements`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: newElementName.trim(), category_id: newElementCategoryId }),
    })
    const elem = await res.json()
    allElements = [...allElements, elem]
    await toggleElement(elem.id)
    newElementName = ''
    addingElement = false
  }

  async function createLocation() {
    if (!newLocationName.trim()) return
    const res = await fetch(`http://localhost:8765/api/projects/${projectId}/locations`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: newLocationName.trim() }),
    })
    const loc = await res.json()
    locations = [...locations, loc]
    formLocationId = loc.id
    newLocationName = ''
    addingLocation = false
    if (formSetId) {
      const currentSet = sets.find(s => s.id === formSetId)
      if (currentSet) {
        await fetch(`http://localhost:8765/api/projects/${projectId}/sets/${formSetId}`, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ location_id: loc.id, name: currentSet.name, int_ext: currentSet.int_ext }),
        })
      }
    }
  }

  function handleClickOutside(e: MouseEvent) {
    if (!(e.target as HTMLElement).closest('.scene-nav')) showSceneDropdown = false
  }
</script>

<svelte:window on:click={handleClickOutside} />

<div class="breakdown">
  {#if loading}
    <div class="state-center"><span class="muted">Cargando...</span></div>
  {:else}
    <div class="nav-bar">
      <button class="nav-arrow" disabled={!prevScene || isNewScene} on:click={() => prevScene && navigateTo(prevScene.id)}>
        <svg width="12" height="12" viewBox="0 0 12 12" fill="none"><path d="M7 2L4 6l3 4" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/></svg>
      </button>

      <div class="scene-nav">
        <button class="scene-selector" on:click|stopPropagation={() => showSceneDropdown = !showSceneDropdown}>
          {#if isNewScene}
            <span class="scene-nav-label muted">Nueva escena</span>
          {:else if scene}
            <span class="scene-nav-badge">{scene.int_ext ?? '—'}</span>
            <span class="scene-nav-label">Esc. {scene.scene_number} — {scene.set_name ?? '—'}</span>
          {:else}
            <span class="scene-nav-label muted">Seleccioná una escena</span>
          {/if}
          <svg width="10" height="10" viewBox="0 0 10 10" fill="none"><path d="M2 4l3 3 3-3" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"/></svg>
        </button>

        {#if showSceneDropdown}
          <div class="scene-dropdown">
            {#each allScenes as s}
              <button class="scene-dropdown-item" class:active={s.id === selectedSceneId} on:click={() => navigateTo(s.id)}>
                <span class="item-badge">{s.int_ext ?? '—'}</span>
                <span>Esc. {s.scene_number} — {s.set_name ?? '—'}</span>
              </button>
            {/each}
            {#if allScenes.length === 0}
              <span class="dropdown-empty">Sin escenas</span>
            {/if}
          </div>
        {/if}
      </div>

      <button class="nav-arrow" disabled={!nextScene || isNewScene} on:click={() => nextScene && navigateTo(nextScene.id)}>
        <svg width="12" height="12" viewBox="0 0 12 12" fill="none"><path d="M5 2l3 4-3 4" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/></svg>
      </button>

      <button class="new-scene-btn" class:active={isNewScene} on:click={startNewScene} title="Nueva escena">
        <svg width="12" height="12" viewBox="0 0 12 12" fill="none"><path d="M6 2v8M2 6h8" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/></svg>
      </button>
    </div>

    {#if !scene && !isNewScene}
      <div class="state-center">
        <p class="empty-title">Ninguna escena seleccionada</p>
        <p class="muted">Seleccioná una escena o creá una nueva</p>
        <button class="btn-primary" style="margin-top:12px" on:click={startNewScene}>+ Nueva escena</button>
      </div>
    {:else}
      <div class="form-scroll">
        {#if scene && !isNewScene}
          <div class="scene-header">
            <div class="scene-badge">{scene.int_ext ?? '—'}</div>
            <div class="scene-info">
              <span class="scene-num">Escena {scene.scene_number}</span>
              <span class="scene-set">{scene.set_name ?? '—'}</span>
            </div>
          </div>
        {:else}
          <div class="scene-header">
            <div class="scene-info">
              <span class="scene-num">Nueva escena</span>
            </div>
          </div>
        {/if}

        <div class="section">
          <div class="field-row">
            <div class="field">
              <label>Nº escena</label>
              <input type="text" bind:value={formSceneNumber} on:input={() => dirty = true} placeholder="1A" />
            </div>
            <div class="field">
              <label>Páginas</label>
              <input type="number" bind:value={formPages} step="0.125" min="0.125" on:input={() => dirty = true} />
            </div>
          </div>
          <div class="field-row">
            <div class="field">
              <label>INT / EXT</label>
              <div class="seg-control">
                {#each ['INT','EXT','INT/EXT'] as opt}
                  <button class="seg-btn" class:active={formIntExt === opt} on:click={() => { formIntExt = opt; dirty = true }}>{opt}</button>
                {/each}
              </div>
            </div>
            <div class="field">
              <label>Momento</label>
              <div class="custom-select-wrap">
                <select bind:value={formDayMomentId} on:change={() => dirty = true}>
                  <option value="">—</option>
                  {#each dayMoments as m}
                    <option value={m.id}>{m.name}</option>
                  {/each}
                </select>
              </div>
            </div>
          </div>
          <div class="field">
            <label>Set (espacio ficcional)</label>
            <div class="field-with-action">
              <div class="custom-select-wrap" style="flex:1">
                <select bind:value={formSetId} on:change={() => dirty = true}>
                  <option value="">—</option>
                  {#each sets as s}
                    <option value={s.id}>{s.name}</option>
                  {/each}
                </select>
              </div>
              <button class="icon-btn" on:click={createSet} title="Nuevo set">+</button>
            </div>
          </div>
          <div class="field">
            <label>Locación (lugar físico)</label>
            <div class="custom-select-wrap">
              <select bind:value={formLocationId} on:change={() => dirty = true}>
                <option value="">—</option>
                {#each locations as l}
                  <option value={l.id}>{l.name}</option>
                {/each}
              </select>
            </div>
            {#if !addingLocation}
              <button class="link-btn" on:click={() => addingLocation = true}>+ Nueva locación</button>
            {:else}
              <div class="inline-add">
                <input type="text" bind:value={newLocationName} placeholder="Nombre de la locación" />
                <button class="btn-sm" on:click={createLocation}>Agregar</button>
                <button class="btn-sm ghost" on:click={() => { addingLocation = false; newLocationName = '' }}>Cancelar</button>
              </div>
            {/if}
          </div>
          <div class="field">
            <label>Sinopsis</label>
            <textarea bind:value={formSynopsis} rows="3" on:input={() => dirty = true} placeholder="Descripción breve..."></textarea>
          </div>
          {#if dirty}
            <button class="btn-save" on:click={isNewScene ? createScene : saveScene} disabled={saving || creatingScene}>
              {#if isNewScene}
                {creatingScene ? 'Creando...' : 'Crear escena'}
              {:else}
                {saving ? 'Guardando...' : 'Guardar cambios'}
              {/if}
            </button>
          {/if}
          {#if isNewScene && !dirty}
            <button class="btn-primary full" on:click={createScene} disabled={creatingScene || !formSceneNumber.trim() || !formSetId}>
              {creatingScene ? 'Creando...' : 'Crear escena'}
            </button>
          {/if}
        </div>

        {#if !isNewScene && scene}
          <div class="section">
            <div class="section-title">Personajes</div>
            <div class="tags">
              {#each allCharacters as char}
                <button class="tag" class:active={sceneCharacters.includes(char.id)} on:click={() => toggleCharacter(char.id)}>
                  {char.name}
                </button>
              {/each}
              {#if allCharacters.length === 0}
                <span class="muted-sm">Sin personajes en el proyecto</span>
              {/if}
            </div>
          </div>

          <div class="section">
            <div class="section-title">Elementos</div>
            {#each categories as cat}
              <div class="category-block">
                <div class="category-label">
                  <span class="category-dot" style="background: {cat.color}"></span>
                  {cat.name}
                </div>
                <div class="tags">
                  {#each allElements.filter(e => e.category_id === cat.id) as elem}
                    <button class="tag" class:active={sceneElements.some(se => se.element_id === elem.id)} on:click={() => toggleElement(elem.id)}>
                      {elem.name}
                    </button>
                  {/each}
                </div>
              </div>
            {/each}
            {#if !addingElement}
              <button class="link-btn" on:click={() => addingElement = true}>+ Agregar elemento</button>
            {:else}
              <div class="inline-add">
                <div class="custom-select-wrap" style="flex:1">
                  <select bind:value={newElementCategoryId}>
                    <option value="">Categoría...</option>
                    {#each categories as cat}
                      <option value={cat.id}>{cat.name}</option>
                    {/each}
                  </select>
                </div>
                <input type="text" bind:value={newElementName} placeholder="Nombre" style="flex:1;min-width:80px" />
                <button class="btn-sm" on:click={createElementAndAdd}>Agregar</button>
                <button class="btn-sm ghost" on:click={() => { addingElement = false; newElementName = '' }}>Cancelar</button>
              </div>
            {/if}
          </div>
        {/if}
      </div>
    {/if}
  {/if}
</div>

<style>
  .breakdown { height: 100%; display: flex; flex-direction: column; overflow: hidden; background: var(--bg-primary); }

  .nav-bar {
    height: 36px; display: flex; align-items: center; gap: 4px;
    padding: 0 8px; border-bottom: 0.5px solid var(--border-subtle);
    flex-shrink: 0; background: var(--bg-secondary);
  }

  .nav-arrow {
    width: 24px; height: 24px; display: flex; align-items: center; justify-content: center;
    border-radius: 4px; color: var(--text-secondary); transition: background 0.1s, color 0.1s; flex-shrink: 0;
  }
  .nav-arrow:hover:not(:disabled) { background: var(--bg-tertiary); color: var(--text-primary); }
  .nav-arrow:disabled { opacity: 0.3; cursor: default; }

  .scene-nav { position: relative; flex: 1; min-width: 0; }

  .scene-selector {
    display: flex; align-items: center; gap: 6px; width: 100%;
    padding: 3px 6px; border-radius: 4px; border: 0.5px solid transparent;
    color: var(--text-primary); transition: background 0.1s, border-color 0.1s; min-width: 0;
  }
  .scene-selector:hover { background: var(--bg-tertiary); border-color: var(--border-subtle); }

  .scene-nav-badge {
    font-size: 9px; font-weight: 600; padding: 1px 5px; border-radius: 3px;
    background: var(--bg-primary); border: 0.5px solid var(--border-subtle);
    color: var(--text-secondary); flex-shrink: 0;
  }
  .scene-nav-label { font-size: 11px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; flex: 1; }

  .scene-dropdown {
    position: absolute; top: calc(100% + 4px); left: 0; right: 0;
    background: var(--bg-primary); border: 0.5px solid var(--border-medium);
    border-radius: var(--radius-md); overflow-y: auto; max-height: 280px;
    z-index: 100; box-shadow: 0 4px 16px rgba(0,0,0,0.1);
  }
  .scene-dropdown-item {
    width: 100%; padding: 7px 10px; text-align: left; font-size: 11px;
    color: var(--text-primary); display: flex; align-items: center; gap: 6px; transition: background 0.1s;
  }
  .scene-dropdown-item:hover { background: var(--bg-secondary); }
  .scene-dropdown-item.active { background: var(--bg-secondary); font-weight: 500; }
  .item-badge {
    font-size: 9px; font-weight: 600; padding: 1px 4px; border-radius: 3px;
    background: var(--bg-secondary); border: 0.5px solid var(--border-subtle);
    color: var(--text-tertiary); flex-shrink: 0;
  }
  .dropdown-empty { display: block; padding: 10px; font-size: 11px; color: var(--text-tertiary); text-align: center; }

  .new-scene-btn {
    width: 24px; height: 24px; border-radius: 4px; display: flex; align-items: center;
    justify-content: center; color: var(--text-tertiary); flex-shrink: 0; transition: background 0.1s, color 0.1s;
  }
  .new-scene-btn:hover, .new-scene-btn.active { background: var(--bg-tertiary); color: var(--text-primary); }

  .form-scroll { flex: 1; overflow-y: auto; padding: 16px; display: flex; flex-direction: column; gap: 0; }

  .scene-header {
    display: flex; align-items: center; gap: 10px;
    padding-bottom: 14px; border-bottom: 0.5px solid var(--border-subtle); margin-bottom: 16px;
  }
  .scene-badge {
    font-size: 10px; font-weight: 600; padding: 3px 7px; border-radius: 4px;
    background: var(--bg-secondary); border: 0.5px solid var(--border-subtle); color: var(--text-secondary);
  }
  .scene-info { display: flex; flex-direction: column; gap: 1px; }
  .scene-num { font-size: 12px; font-weight: 600; color: var(--text-primary); }
  .scene-set { font-size: 11px; color: var(--text-tertiary); }

  .section { padding-bottom: 16px; margin-bottom: 16px; border-bottom: 0.5px solid var(--border-subtle); display: flex; flex-direction: column; gap: 10px; }
  .section:last-child { border-bottom: none; }
  .section-title { font-size: 10px; font-weight: 600; color: var(--text-tertiary); text-transform: uppercase; letter-spacing: 0.06em; }

  .field { display: flex; flex-direction: column; gap: 4px; flex: 1; }
  .field-row { display: flex; gap: 10px; }
  .field-with-action { display: flex; gap: 6px; align-items: center; }

  label { font-size: 10px; font-weight: 500; color: var(--text-tertiary); text-transform: uppercase; letter-spacing: 0.04em; }

  .seg-control {
    display: flex; border: 0.5px solid var(--border-subtle);
    border-radius: var(--radius-sm); overflow: hidden; background: var(--bg-secondary);
  }
  .seg-btn {
    flex: 1; font-size: 11px; padding: 5px 4px; text-align: center;
    color: var(--text-tertiary); transition: background 0.1s, color 0.1s;
    border-right: 0.5px solid var(--border-subtle);
  }
  .seg-btn:last-child { border-right: none; }
  .seg-btn.active { background: var(--bg-primary); color: var(--text-primary); font-weight: 500; }

  .custom-select-wrap { position: relative; }
  .custom-select-wrap select {
    appearance: none; -webkit-appearance: none;
    font-size: 12px; color: var(--text-primary); background: var(--bg-secondary);
    border: 0.5px solid var(--border-subtle); border-radius: var(--radius-sm);
    padding: 5px 28px 5px 8px; width: 100%; transition: border-color 0.1s;
    font-family: inherit; cursor: pointer;
    background-image: url("data:image/svg+xml,%3Csvg width='10' height='10' viewBox='0 0 10 10' fill='none' xmlns='http://www.w3.org/2000/svg'%3E%3Cpath d='M2 4l3 3 3-3' stroke='%23888' stroke-width='1.2' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E");
    background-repeat: no-repeat; background-position: right 8px center;
  }
  .custom-select-wrap select:focus { outline: none; border-color: var(--border-medium); }

  input, textarea {
    font-size: 12px; color: var(--text-primary); background: var(--bg-secondary);
    border: 0.5px solid var(--border-subtle); border-radius: var(--radius-sm);
    padding: 5px 8px; width: 100%; transition: border-color 0.1s;
    font-family: inherit; resize: vertical;
  }
  input:focus, textarea:focus { outline: none; border-color: var(--border-medium); }

  .icon-btn {
    width: 28px; height: 28px; border-radius: var(--radius-sm);
    border: 0.5px solid var(--border-subtle); background: var(--bg-secondary);
    color: var(--text-secondary); font-size: 16px; display: flex;
    align-items: center; justify-content: center; flex-shrink: 0;
    transition: background 0.1s, color 0.1s;
  }
  .icon-btn:hover { background: var(--bg-tertiary); color: var(--text-primary); }

  .tags { display: flex; flex-wrap: wrap; gap: 5px; }
  .tag {
    font-size: 11px; padding: 3px 9px; border-radius: 99px;
    border: 0.5px solid var(--border-subtle); color: var(--text-secondary);
    background: var(--bg-secondary); cursor: pointer; transition: all 0.1s;
  }
  .tag:hover { border-color: var(--border-medium); color: var(--text-primary); }
  .tag.active { background: var(--text-primary); color: var(--bg-primary); border-color: transparent; }

  .category-block { display: flex; flex-direction: column; gap: 6px; margin-bottom: 10px; }
  .category-label { display: flex; align-items: center; gap: 5px; font-size: 11px; font-weight: 500; color: var(--text-secondary); }
  .category-dot { width: 8px; height: 8px; border-radius: 50%; flex-shrink: 0; }

  .link-btn { font-size: 11px; color: var(--text-tertiary); padding: 2px 0; text-align: left; transition: color 0.1s; }
  .link-btn:hover { color: var(--text-primary); }

  .inline-add { display: flex; gap: 6px; align-items: center; flex-wrap: wrap; }

  .btn-sm {
    font-size: 11px; padding: 4px 10px; border-radius: var(--radius-sm);
    background: var(--text-primary); color: var(--bg-primary); white-space: nowrap; transition: opacity 0.1s;
  }
  .btn-sm:hover { opacity: 0.8; }
  .btn-sm.ghost { background: transparent; color: var(--text-secondary); border: 0.5px solid var(--border-subtle); }
  .btn-sm.ghost:hover { background: var(--bg-secondary); }

  .btn-primary {
    padding: 7px 14px; border-radius: var(--radius-md);
    background: var(--text-primary); color: var(--bg-primary);
    font-size: 12px; font-weight: 500; transition: opacity 0.1s;
  }
  .btn-primary:hover:not(:disabled) { opacity: 0.82; }
  .btn-primary:disabled { opacity: 0.4; cursor: default; }
  .btn-primary.full { width: 100%; text-align: center; margin-top: 4px; }

  .btn-save {
    padding: 6px 14px; border-radius: var(--radius-md);
    background: #3B82F6; color: white;
    font-size: 12px; font-weight: 500; transition: opacity 0.1s;
    align-self: flex-start;
  }
  .btn-save:hover:not(:disabled) { opacity: 0.85; }
  .btn-save:disabled { opacity: 0.5; cursor: default; }

  .state-center { display: flex; flex-direction: column; align-items: center; justify-content: center; height: 100%; gap: 6px; text-align: center; }
  .empty-title { font-size: 13px; font-weight: 500; color: var(--text-primary); }
  .muted { font-size: 12px; color: var(--text-tertiary); }
  .muted-sm { font-size: 11px; color: var(--text-tertiary); }
</style>
