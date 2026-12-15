(() => {
  const archive = document.querySelector('#archive')
  const form = () => document.querySelector('#filters')
  const field = name => form().elements.namedItem(name)
  let pending, timer, editing = false
  const status = document.createElement('div')
  status.setAttribute('role', 'status')
  status.className = 'register-status'
  archive.before(status)

  const qualifiers = {
    topic:'tag', impact:'impact', source:'source', category:'category',
    stock:'stock', from:'from', to:'to', exact:'exact', body:'body'
  }
  const hints = {
    topic:'Browse topics', impact:'High, medium or low', source:'Exchange or regulator',
    category:'Notice category', stock:'Symbol or code', from:'Start date · YYYY-MM-DD',
    to:'End date · YYYY-MM-DD', exact:'Match phrase', body:'Include notice body'
  }
  const freeValue = key => ['stock','from','to'].includes(key)
  function applied(key) {
    const control = field(qualifiers[key])
    if (key==='topic') return [...control.selectedOptions].map(o=>o.value)
    if (key==='source') return [...control].filter(c=>c.checked).map(c=>c.value)
    if (key==='body') return control.checked ? ['false'] : []
    if (key==='exact') return control.checked ? ['true'] : []
    return control.value ? [control.value] : []
  }
  function format(key) {
    return applied(key).map(value=>key+':'+(key==='stock'?value.toUpperCase():value))
  }
  function recognized({key,value}) {
    if (!key || !value) return false
    if (key==='stock') return true
    if (key==='from' || key==='to') return /^\d{4}-\d{2}-\d{2}$/.test(value)
    if (key==='exact' || key==='body') return ['true','false','1','0'].includes(value)
    const control = field(qualifiers[key])
    return [...(control.options || control)].some(item=>item.value===value)
  }

  // Paint a non-interactive copy so native selection, undo and paste still work.
  function paint(box) {
    const ink = box.previousElementSibling
    ink.replaceChildren()
    let offset = 0
    for (const part of parts(box.value)) {
      if (!recognized(part)) continue
      const mark = document.createElement('mark')
      const value = document.createElement('span')
      const split = part.key.length + 1
      value.textContent = part.word.slice(split)
      mark.append(part.word.slice(0,split),value)
      ink.append(box.value.slice(offset,part.start),mark)
      offset = part.end
    }
    if (offset) ink.append(box.value.slice(offset), '\u200b')
    ink.style.right = (box.offsetWidth-box.clientWidth-3)+'px'
    ink.scrollTop = box.scrollTop
  }
  function resize() {
    const box=input()
    box.style.height='auto'
    box.style.height=box.scrollHeight+'px'
    paint(box)
  }
  window.addEventListener('resize',resize)
  const input = () => field('q')
  let options = [], active = -1, token, restoring = false, saved

  // Keep quoted phrases intact, including literal strings like "impact:high".
  function parts(text) {
    return [...text.matchAll(/"[^"]*"?|\S+/g)].map(({0:word, index:start}) => {
      const match = /^([a-z]+):(.*)$/i.exec(word)
      const key = match?.[1].toLowerCase()
      return {word, start, end:start+word.length, key:Object.hasOwn(qualifiers,key)?key:undefined, value:match?.[2].toLowerCase()}
    })
  }
  let tagTimer, tagRequest
  function closeChoices() {
    clearTimeout(tagTimer)
    tagRequest?.abort()
    options = []
    active = -1
    document.querySelector('#suggest').hidden = true
    input().setAttribute('aria-expanded','false')
    input().removeAttribute('aria-activedescendant')
  }
  function highlight(index) {
    const items = document.querySelector('#choices').children
    active = index
    for (let i=0; i<items.length; i++) items[i].setAttribute('aria-selected',i===index)
    if (items[index]) {
      input().setAttribute('aria-activedescendant',items[index].id)
      items[index].scrollIntoView({block:'nearest'})
    }
  }
  function suggest(browse=false) {
    closeChoices()
    const box = input()
    const cursor = box.selectionStart
    const tokens = parts(box.value)
    token = tokens.find(t=>t.start<=cursor && cursor<=t.end) || {word:'',start:cursor,end:cursor}
    if (token.word.startsWith('"')) return
    const key = token.key
    if (key) {
      const prefix = browse ? "" : token.value
      const control = field(qualifiers[key])
      if (key==='source') {
        options = [...control].filter(c=>c.value.includes(prefix) &&
          !tokens.some(t=>t.start!==token.start && t.key===key && t.value===c.value))
          .map(c=>({label:c.parentElement.textContent.trim().split(' (')[0],
            hint:Number(c.parentElement.textContent.match(/\((\d+)\)/)[1]).toLocaleString('en-IN'),insert:key+':'+c.value}))
      } else if (key==='exact'||key==='body') {
        options = ['true','false'].filter(v=>v.startsWith(prefix))
          .map(v=>({label:v,hint:hints[key],insert:key+':'+v}))
      } else if (!freeValue(key)) {
        const list = [...control.options].filter(o=>o.value && o.value.includes(prefix) &&
          (key!=='topic' || !tokens.some(t=>t.start!==token.start && t.key===key && t.value===o.value)))
        list.sort((a,b)=>Number(b.value.startsWith(prefix))-Number(a.value.startsWith(prefix)))
        options = list.map(o=>({
          label:o.textContent.replace(/ \(\d+\)$/,''),
          hint:Number(o.textContent.match(/\((\d+)\)$/)[1]).toLocaleString('en-IN'),
          insert:key+':'+o.value,slug:o.value,group:key==='topic'?o.parentElement.label:null
        }))
      }
      if (browse && token.value) {
        const remove = {label:'Remove '+key+' filter', hint:'×', insert:''}
        if (options.length>5) options.unshift(remove)
        else options.push(remove)
      }
    } else {
      options = Object.keys(qualifiers)
        .filter(k=>k.startsWith(token.word.toLowerCase()) && (k==='source' || k==='topic' || !tokens.some(t=>t.key===k)))
        .map(k=>({label:k+':',hint:hints[k],insert:k+':'}))
      if (!options.length) return
    }
    renderChoices(key,browse)
    if (key==='topic' && !browse && token.value.length>=2) {
      const prefix = token.value
      tagTimer = setTimeout(()=>suggestTags(prefix),160)
    }
  }
  async function suggestTags(prefix) {
    const request = tagRequest = new AbortController()
    try {
      const response = await fetch('/tags/?format=suggest&q='+encodeURIComponent(prefix), {signal:request.signal})
      if (!response.ok) return
      const tags = await response.json()
      if (request.signal.aborted) return
      const extra = tags.filter(tag=>!applied('topic').includes(tag) && !options.some(o=>o.slug===tag)).map(tag=>({
        label:tag.replaceAll('-',' '),slug:tag,insert:'topic:'+tag,group:'Other tags',hint:'Tag'
      }))
      if (!extra.length) return
      options.push(...extra)
      renderChoices('topic',false,active)
    } catch {
      // The local topic list and direct text entry still work offline.
    }
  }
  function renderChoices(key,browse,previous=-1) {
    const box = input()
    const choices = document.querySelector('#choices')
    const scroll = choices.scrollTop
    choices.replaceChildren()
    for (const [i,o] of options.entries()) {
      const item = document.createElement('div')
      item.id = 'suggestion-'+i
      item.setAttribute('role','option')
      item.dataset.index = i
      const name = document.createElement('span')
      name.textContent = o.label
      if (o.group && o.group!==options[i-1]?.group) {
        const heading = document.createElement('strong')
        heading.className = 'choice-group'
        heading.textContent = o.group
        name.prepend(heading)
      }
      if (o.slug && o.slug.includes('-')) {
        const slug = document.createElement('small')
        slug.textContent = o.slug
        name.append(slug)
      }
      const hint = document.createElement('span')
      hint.textContent = o.hint
      item.append(name,hint)
      choices.append(item)
    }
    document.querySelector('#suggest-label').textContent = !key ? 'Filter by' :
      freeValue(key) || ['exact','body'].includes(key) ? hints[key] :
      !options.length ? 'No matching values in these results' : key+' · matching notices'
    document.querySelector('#suggest').hidden = false
    box.setAttribute('aria-expanded','true')
    choices.scrollTop = previous>=0 ? scroll : 0
    if (previous>=0) highlight(previous)
    else if (browse) {
      const selected = options.findIndex(o=>o.insert===token.word.toLowerCase())
      if (selected>=0) highlight(selected)
    } else if (key && options[0]?.insert) highlight(0)
  }
  function insert(value) {
    const box = input()
    const complete = !value.endsWith(':')
    const suffix = box.value.slice(token.end)
    const replacement = value + (value && complete && !suffix.startsWith(' ') ? ' ' : '')
    box.setRangeText(replacement, token.start, token.end, 'end')
    if (!value) box.value = box.value.trim().replace(/  +/g,' ')
    resize()
    saved = null
    box.focus({preventScroll:true})
    closeChoices()
    if (complete) submit()
    else suggest()
  }
  function shortcut(key) {
    clearTimeout(timer)
    pending?.abort()
    const box = input()
    if (saved != null) { box.value = saved; resize() }
    saved = box.value
    const existing = key!=='topic' && parts(box.value).find(t=>t.key===key)
    if (existing) {
      box.focus()
      box.setSelectionRange(existing.start+key.length+1,existing.end)
      suggest(true)
    } else {
      const end = box.value.length
      token = {start:end,end}
      const previous = saved
      insert((end && !/\s$/.test(box.value)?' ':'')+key+':')
      saved = previous
    }
  }
  function setupSearch(raw) {
    const box = input()
    box.addEventListener('scroll',()=>{ box.previousElementSibling.scrollTop = box.scrollTop })
    const filters = Object.keys(qualifiers).flatMap(format)
    for (const key of ['topic','impact']) {
      const menu = field(qualifiers[key])
      menu.hidden = true
      const button = archive.querySelector('[data-key="'+key+'"]')
      button.classList.toggle('selected',!!menu.value)
      button.setAttribute('aria-label',key==='topic' && menu.value ? 'Add another topic' : menu.value ? 'Change '+key+' '+menu.value : 'Filter by '+key)
    }
    saved = null
    box.value = raw ?? [box.value,...filters].filter(Boolean).join(' ')
    resize()
    box.setAttribute('role','combobox')
    box.setAttribute('aria-autocomplete','list')
    box.setAttribute('aria-controls','choices')
    archive.querySelector('.shortcuts').hidden = false
    archive.querySelector('#more').hidden = false
    archive.querySelector('[type=submit]').textContent = 'Done'
    closeChoices()
  }
  archive.addEventListener('focusin',e=>{
    if (!restoring && e.target===input()) suggest()
  })
  archive.addEventListener('focusout',e=>{
    if (e.target===input()) {
      if (saved!=null && !e.relatedTarget?.closest('[data-key]')) {
        input().value = saved
        resize()
        saved = null
      }
      closeChoices()
    }
  })
  archive.addEventListener('mousemove',e=>{
    const item = e.target.closest('[role=option]')
    if (item && active!==Number(item.dataset.index)) highlight(Number(item.dataset.index))
  })
  archive.addEventListener('mousedown',e=>{
    if (e.target.closest('[role=option]')) e.preventDefault()
  })
  archive.addEventListener('keydown',e=>{
    if (e.target!==input() || e.isComposing) return
    if (e.key==='Escape' && !document.querySelector('#suggest').hidden) {
      e.preventDefault()
      if (saved != null) {
        input().value = saved
        resize()
        saved = null
      } else if (token.key) {
        const old = format(token.key).find(v=>!parts(input().value).some(t=>t.start!==token.start && t.word===v))
        input().setRangeText(old || '',token.start,token.end,'end')
        resize()
        clearTimeout(timer)
      }
      closeChoices()
    } else if (['ArrowDown','ArrowUp'].includes(e.key) && (options.length || input().scrollHeight<30)) {
      e.preventDefault()
      if (!options.length) {suggest(); if(options.length) highlight(e.key==='ArrowDown'?0:options.length-1)}
      else highlight(active<0 ? (e.key==='ArrowDown'?0:options.length-1) :
        (active+(e.key==='ArrowDown'?1:-1)+options.length)%options.length)
    } else if (options.length && (e.key==='Enter' && active>=0 || e.key==='Tab' && !e.shiftKey && token.word)) {
      e.preventDefault()
      insert(options[Math.max(0,active)].insert)
    } else if (e.key==='Enter') {
      e.preventDefault()
      closeChoices()
      submit()
    }
  })

  archive.addEventListener('keyup',e=>{
    if (e.target===input() && ['ArrowLeft','ArrowRight','Home','End'].includes(e.key)) suggest()
  })

  function dateRanges() {
    // Take the calendar date in India, then do date-only arithmetic in UTC.
    const [day,month,year] = new Intl.DateTimeFormat('en-GB',{timeZone:'Asia/Kolkata'})
      .format(new Date()).split('/').map(Number)
    const date = (d,m=month,y=year) => new Date(Date.UTC(y,m-1,d)).toISOString().slice(0,10)
    const today = date(day)
    return {
      'Any time':['',''],
      'Today':[today,today],
      'Yesterday':[date(day-1),date(day-1)],
      'Last 7 days':[date(day-6),today],
      'Last 30 days':[date(day-29),today],
      'Last month':[date(1,month-1),date(0)],
      'This month':[date(1),today],
      'This year':[date(1,1),today],
      'This FY':[date(1,4,month<4 ? year-1 : year),today]
    }
  }
  function showRanges() {
    const menu = field('range')
    menu.parentElement.hidden = false
    menu.replaceChildren()
    let selected = ''
    for (const [label,[from,to]] of Object.entries(dateRanges())) {
      const option = new Option(label,label)
      option.title = from ? from+' to '+to+' (IST)' : 'Clear both dates'
      if (label==='This FY') option.title = 'Indian financial year · '+option.title
      if (field('from').value===from && field('to').value===to) selected ||= label
      menu.add(option)
    }
    if (!selected) {
      const custom = new Option('Custom','')
      custom.disabled = true
      menu.add(custom)
    }
    menu.value = selected
  }
  function expand(open) {
    if (open) showRanges()
    document.querySelector('#advanced').hidden = !open
    document.querySelector('#more').setAttribute('aria-expanded', open)
  }

  function initialise(open,raw) {
    setupSearch(raw)
    expand(open)
    const shown = document.querySelector('#shown')
    const total = Number(shown.textContent)
    shown.textContent = total.toLocaleString('en-IN') + (total===1 ? ' notice' : ' notices')
    const order = field('sort').value
    const key = !order || order === 'oldest' ? 'date' : order.replace(/^-/, '')
    const col = archive.querySelector('[data-sort="'+key+'"]')
    if (col) {
      col.setAttribute('aria-pressed','true')
      col.querySelector('span').textContent = !order || order.startsWith('-') ? '↓' : '↑'
    }
    document.title = archive.querySelector('h1').textContent + ' | Exchange Circulars'
    const feed = archive.querySelector('.subscribe').href
    const alternate = document.querySelector('link[rel=alternate]')
    alternate.href = feed
    alternate.title = archive.querySelector('.feed-panel strong').textContent
    archive.querySelector('.feed-url input').value = feed
    archive.querySelector('[data-copy]').hidden = false
  }
  initialise(false)
  document.fonts.ready.then(resize)
  archive.addEventListener('focusout',e=>{ if (e.target.matches('input,textarea') && !archive.hasAttribute('aria-busy')) editing=false })

  async function load(url, mode, top=false,raw,anchor) {
    clearTimeout(timer)
    pending?.abort()
    const request = pending = new AbortController()
    status.textContent = ''
    archive.setAttribute('aria-busy','true')
    try {
      const headers = {'X-Register':'1'}
      if (anchor) headers['X-Register-Anchor'] = anchor.dataset.id
      const res = await fetch(url, {headers,signal:request.signal})
      if (!res.ok) throw new Error(res.status === 400 ? await res.text() : 'Unable to load notices. Please try again.')
      const html = await res.text()
      if (request !== pending) return
      const focus = document.activeElement
      const open = !document.querySelector('#advanced').hidden
      const name = focus.name
      const start = focus.selectionStart, end = focus.selectionEnd
      const expanded = new Map([...archive.querySelectorAll('.row[open]')].map(row=>[row.dataset.id,row]))
      const position = anchor?.getBoundingClientRect().top
      const oldQuery = archive.querySelector('.grid').dataset.query
      archive.innerHTML = html
      initialise(open,raw)
      const grid = archive.querySelector('.grid')
      let current
      for (const row of grid.querySelectorAll('.row')) {
        if (row.dataset.id===anchor?.dataset.id) current = row
        const prior = expanded.get(row.dataset.id)
        if (!prior) continue
        if (prior.dataset.loaded==='ready' && grid.dataset.query===oldQuery) {
          row.querySelector('.preview').replaceWith(prior.querySelector('.preview'))
          row.dataset.loaded = 'ready'
          contextualTags(row)
          highlightPreview(row)
        }
        row.open = true
        title(row)
      }
      if (current) {
        const targetURL = new URL(url,location.href)
        if (Number(grid.dataset.page)>1) targetURL.searchParams.set('page',grid.dataset.page)
        else targetURL.searchParams.delete('page')
        url = targetURL
        const target = focus.dataset.tag ? [...current.querySelectorAll('[data-tag]')].find(a=>a.dataset.tag===focus.dataset.tag) : current.querySelector('.source')
        target?.focus({preventScroll:true})
        scrollBy(0,current.getBoundingClientRect().top-position)
      }
      if (mode && new URL(url,location.href).href!==location.href) history[mode+'State']({},'',url)
      if (name === 'page') {
        archive.querySelector('#jump [name=page]')?.focus({preventScroll:true})
      } else if (name) {
        const target = name === 'source' ? [...field(name)].find(el => el.value === focus.value) : field(name)
        restoring = true
        target?.focus({preventScroll:true})
        restoring = false
        if (start != null && raw!=null) target?.setSelectionRange(start,end)
      }
      if (top) scrollTo(0,0)
      status.classList.add('sr-only')
      status.textContent = document.querySelector('#shown').textContent
    } catch (err) {
      if (err.name !== 'AbortError') {
        status.classList.remove('sr-only')
        status.textContent = err.message
      }
    } finally {
      if (request === pending) archive.removeAttribute('aria-busy')
    }
  }
  function submit(typing=false) {
    const params = new URLSearchParams()
    const raw = input().value
    const text = []
    for (const [key,value] of new FormData(form())) {
      if (['sort','per_page'].includes(key) && value) params.set(key,value)
    }
    for (const t of parts(raw)) {
      if (!t.key) text.push(t.word)
      else if (!t.value) continue
      else if (t.key==='source' || t.key==='topic') {
        const name = qualifiers[t.key]
        if (!params.getAll(name).includes(t.value)) params.append(name,t.value)
      }
      else if (t.key==='body'||t.key==='exact') {
        if (!['true','false','1','0'].includes(t.value)) {
          status.classList.remove('sr-only')
          status.textContent = 'Use '+t.key+':true or '+t.key+':false'
          return
        }
        params.set(t.key,['true','1'].includes(t.value)?'1':'0')
      }
      else params.set(qualifiers[t.key],t.value)
    }
    if (text.length) params.set('q',text.join(' '))
    load(params.size ? '/?'+params : '/', typing && editing ? 'replace':'push',false,raw)
    editing = typing
  }
  function syncControl(control) {
    const key = control.name
    if (!Object.hasOwn(qualifiers,key)) return
    const other = parts(input().value).filter(t=>t.key!==key).map(t=>t.word)
    input().value = [...other,...format(key)].join(' ')
    resize()
  }
  archive.addEventListener('submit',e=>{
    e.preventDefault()
    if (e.target.id==='jump') {
      const url = new URL(location.href)
      url.searchParams.set('page',e.target.elements.page.value)
      editing = false
      return load(url,'push',true)
    }
    closeChoices()
    expand(false)
    submit()
  })
  archive.addEventListener('input',e=>{
    if (!['stock','q'].includes(e.target.name)) return
    if (e.isComposing) { if (e.target===input()) resize(); return }
    pending?.abort()
    clearTimeout(timer)
    status.textContent = ''
    if (e.target===input()) {
      resize()
      suggest()
      if (freeValue(token.key) && token.value) {
        if (token.key!=='stock' && !/^\d{4}-\d{2}-\d{2}$/.test(token.value)) return
        timer = setTimeout(()=>submit(true),280)
        return
      }
      if (token.key && (!token.value || !options.some(o=>o.insert===token.word.toLowerCase()))) return
    }
    if (e.target.name==='stock') syncControl(e.target)
    timer = setTimeout(()=>submit(true),280)
  })
  archive.addEventListener('change',e=>{
    if (e.target===field('range')) {
      const [from,to] = dateRanges()[e.target.value]
      field('from').value = from
      field('to').value = to
      syncControl(field('from'))
      syncControl(field('to'))
      submit()
    } else if (e.target.matches('select,input[type=checkbox],input[type=date]')) {
      syncControl(e.target)
      submit()
    }
  })
  archive.addEventListener('click',e=>{
    const item = e.target.closest('[role=option]')
    if (item && options[item.dataset.index]) return insert(options[item.dataset.index].insert)
    if (e.target===input()) {
      const pos = input().selectionStart
      const part = parts(input().value).find(t=>t.start<=pos && t.end>=pos)
      return suggest(part?.key && applied(part.key).includes(part.value))
    }
    if (e.target.closest('.querybox .search')) return input().focus()
    const key = e.target.closest('[data-key]')?.dataset.key
    if (key) return shortcut(key)
    const link = e.target.closest('a[data-register]')
    if (link && !e.metaKey && !e.ctrlKey && !e.shiftKey && !e.altKey) {
      e.preventDefault()
      editing = false
      const anchor = link.closest('.row')
      load(link.href,'push',!anchor,undefined,anchor)
    }
    if (e.target.closest('#more')) expand(document.querySelector('#advanced').hidden)
    const sort = e.target.closest('[data-sort]')?.dataset.sort
    if (sort) {
      const menu = field('sort')
      menu.value = sort === 'date' ? (menu.value ? '' : 'oldest') : menu.value === sort ? '-'+sort : sort
      submit()
    }
  })
  window.addEventListener('popstate',()=>{editing=false;load(location.href,null)})
  document.addEventListener('keydown',e=>{
    if (e.key==='/' && !e.target.matches('input,select,textarea') && !e.metaKey && !e.ctrlKey) {
      e.preventDefault()
      field('q').focus()
    }
  })
  function title(row) {
    const subject=row.querySelector('.subject')
    row.querySelector('h2').hidden = subject.scrollWidth <= subject.clientWidth+1
  }
  window.addEventListener('resize',()=>archive.querySelectorAll('.row[open]').forEach(title))
  function contextualTags(row) {
    // Build real links so keyboard navigation and opening a new tab keep the same filters.
    const first = row.closest('.grid').dataset.first
    for (const link of row.querySelectorAll('a[data-tag]')) {
      const url = new URL(first,location.href)
      url.searchParams.delete('page')
      const tag = link.dataset.tag
      const selected = url.searchParams.getAll('tag').includes(tag)
      if (selected) url.searchParams.delete('tag',tag)
      else url.searchParams.append('tag',tag)
      link.href = url
      link.dataset.register = ''
      link.classList.toggle('included',selected)
      link.title = selected ? 'Remove from this search' : 'Add to this search'
      link.setAttribute('aria-label',link.title+' · '+link.textContent)
    }
  }
  function highlightPreview(row) {
    const query = row.closest('.grid').dataset.query.replace(/^"+|"+$/g,'').trim()
    if (!query) return
    const excerpt = row.querySelector('.excerpt')
    const term = [query,...query.split(/\s+/)].find(t=>!excerpt || excerpt.textContent.toLowerCase().includes(t.toLowerCase()))
    if (!term) return
    const pattern = new RegExp(term.replace(/[.*+?^${}()|[\]\\]/g,'\\$&'),'gi')
    function highlightText(el) {
      const text = el.textContent
      let offset = 0
      const fragment = document.createDocumentFragment()
      for (const match of text.matchAll(pattern)) {
        const mark = document.createElement('mark')
        mark.textContent = match[0]
        fragment.append(text.slice(offset,match.index),mark)
        offset = match.index + match[0].length
      }
      if (!offset) return false
      el.replaceChildren(fragment,text.slice(offset))
      return true
    }
    let found = false
    for (const el of row.querySelectorAll('.subject, h2, .brief li, section:not(.similar) p, .related a, .related span')) {
      if (highlightText(el)) found = true
    }
    if (excerpt && !found) excerpt.hidden = !highlightText(excerpt)
  }
  archive.addEventListener('toggle',async e=>{
    const row=e.target
    if (!row.matches('.row[open]')) return
    title(row)
    if (row.dataset.loaded) return
    row.dataset.loaded = 'true'
    try {
      const res=await fetch('/preview/'+encodeURIComponent(row.dataset.id))
      if (!res.ok) throw new Error()
      const html=await res.text()
      if (!row.isConnected) return
      const panel=row.querySelector('.preview')
      panel.querySelectorAll('section').forEach(el=>el.remove())
      panel.insertAdjacentHTML('beforeend',html)
      row.dataset.loaded = 'ready'
    } catch {
      delete row.dataset.loaded
    }
    if (!row.isConnected) return
    contextualTags(row)
    highlightPreview(row)
  },true)
})()
