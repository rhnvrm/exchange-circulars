(() => {
  const directory = document.querySelector('#directory')
  const search = () => directory.querySelector('[type=search]')
  let timer, pending, editing = false

  function formatResults() {
    const words = search().value.trim().split(/[\s-]+/).filter(Boolean)
    if (words.length && directory.querySelector('.scope')) {
      const pattern = new RegExp(words.map(w=>w.replace(/[.*+?^${}()|[\]\\]/g,'\\$&')).join('|'),'gi')
      for (const el of directory.querySelectorAll('.index-entry>span:first-child')) {
        const text = el.firstChild
        const parts = document.createDocumentFragment()
        let start = 0
        for (const match of text.data.matchAll(pattern)) {
          const mark = document.createElement('mark')
          mark.textContent = match[0]
          parts.append(text.data.slice(start,match.index),mark)
          start = match.index + match[0].length
        }
        text.replaceWith(parts,text.data.slice(start))
      }
    }
    for (const el of directory.querySelectorAll('#result-count,.frequency')) {
      el.textContent = el.textContent.replace(/^\d+/, n => Number(n).toLocaleString('en-IN'))
    }
  }
  formatResults()

  async function load(url, mode, top=false) {
    clearTimeout(timer)
    pending?.abort()
    const request = pending = new AbortController()
    directory.setAttribute('aria-busy','true')
    try {
      const response = await fetch(url, {headers:{'X-Register':'1'},signal:request.signal})
      if (!response.ok) throw new Error()
      const html = await response.text()
      if (pending !== request) return
      const field = search()
      const focused = document.activeElement === field
      const start = field.selectionStart, end = field.selectionEnd
      const jumping = document.activeElement.name==='page'
      const focusURL = document.activeElement.href
      directory.innerHTML = html
      formatResults()
      if (mode && url.href !== location.href) history[mode+'State']({},'',url)
      if (focused) {
        search().focus({preventScroll:true})
        search().setSelectionRange(start,end)
      } else if (jumping) {
        directory.querySelector('#jump [name=page]')?.focus({preventScroll:true})
      } else if (focusURL) {
        const target = [...directory.querySelectorAll('[data-directory]')].find(a=>a.href===focusURL)
        target?.focus({preventScroll:true})
      }
      if (top) scrollTo(0,0)
    } catch (err) {
      if (err.name !== 'AbortError') location.assign(url)
    } finally {
      if (pending===request) directory.removeAttribute('aria-busy')
    }
  }
  function submit(form, typing=false) {
    const url = new URL(form.action)
    url.search = new URLSearchParams(new FormData(form))
    if (!url.searchParams.get('q')) url.searchParams.delete('q')
    load(url,typing && editing ? 'replace':'push')
    editing = typing
  }
  directory.addEventListener('input',e=>{
    if (e.target!==search()) return
    clearTimeout(timer)
    pending?.abort()
    if (!e.isComposing) timer = setTimeout(()=>submit(search().form,true),220)
  })
  directory.addEventListener('submit',e=>{e.preventDefault();submit(e.target)})
  directory.addEventListener('click',e=>{
    const link = e.target.closest('[data-directory]')
    if (!link || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return
    e.preventDefault()
    editing = false
    const url = new URL(link.href)
    if (link.closest('#initials,.ordering')) {
      if (search().value) url.searchParams.set('q',search().value)
      else url.searchParams.delete('q')
    }
    load(url,'push',!!link.closest('#pages'))
  })
  window.addEventListener('popstate',()=>{editing=false;load(new URL(location.href),null)})
  document.addEventListener('keydown',e=>{
    if (e.key==='/' && !e.target.matches('input') && !e.metaKey && !e.ctrlKey) {
      e.preventDefault()
      search().focus()
    }
  })
})()
