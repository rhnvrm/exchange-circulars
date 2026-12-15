(() => {
  const builder = document.querySelector('#feed-builder')
  if (builder) {
    const output = builder.querySelector('.feed-url')
    const preview = builder.querySelector('.feed-output a')
    function update() {
      const url = new URL(builder.action)
      for (const [key,value] of new FormData(builder)) {
        if (value.trim()) url.searchParams.append(key,value.trim())
      }
      output.querySelector('input').value = url.href
      output.querySelector('button').textContent = 'Copy URL'
      preview.href = '/'+url.search
    }
    const topics = builder.querySelector('.feed-topics')
    const menu = builder.elements.tag
    menu.addEventListener('change',()=>{
      if (!menu.value) return
      const option = menu.selectedOptions[0]
      const field = document.createElement('input')
      field.type = 'hidden'
      field.name = 'tag'
      field.value = option.value
      const remove = document.createElement('button')
      remove.type = 'button'
      remove.textContent = option.textContent+' ×'
      remove.setAttribute('aria-label','Remove '+option.textContent)
      remove.onclick = ()=>{
        option.disabled = false
        remove.remove()
        field.remove()
        menu.options[0].textContent = topics.childElementCount ? 'Add topic' : 'All topics'
        menu.focus()
        update()
      }
      topics.append(field,remove)
      menu.selectedIndex = 0
      menu.options[0].textContent = 'Add topic'
      option.disabled = true
      update()
    })
    output.hidden = preview.hidden = false
    builder.addEventListener('input',update)
    builder.addEventListener('reset',()=>{
      topics.replaceChildren()
      for (const option of menu.options) option.disabled = false
      menu.options[0].textContent = 'All topics'
      setTimeout(update)
    })
    builder.addEventListener('submit',e=>{
      e.preventDefault()
      update()
      location.assign(output.querySelector('input').value)
    })
    document.querySelectorAll('[data-copy]').forEach(button=>button.hidden=false)
    update()
  }

  document.addEventListener('click',async e=>{
    const panel = document.querySelector('.subscription[open]')
    if (panel && !panel.contains(e.target)) panel.open = false
    if (e.target.matches('.feed-url input')) e.target.select()
    const button = e.target.closest('[data-copy]')
    if (!button) return
    const input = button.parentElement.querySelector('input')
    const url = input ? input.value : button.previousElementSibling.href
    try {
      await navigator.clipboard.writeText(url)
      button.textContent = 'Copied'
    } catch {
      if (input) {
        input.focus()
        input.select()
        button.textContent = 'Copy manually'
      } else {
        window.prompt('Copy this feed URL',url)
      }
    }
    setTimeout(()=>button.textContent='Copy URL',2000)
  })
  document.addEventListener('keydown',e=>{
    if (e.key!=='Escape') return
    const panel = document.querySelector('.subscription[open]')
    if (panel) {
      panel.open = false
      panel.querySelector('summary').focus()
    }
  })
})()
