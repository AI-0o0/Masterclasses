const $ = selector => document.querySelector(selector);
const nav = $('#chapter-nav');
const content = $('#content');
const search = $('#search');
const completed = new Set(JSON.parse(localStorage.getItem('fde-completed') || '[]'));
let current = 0;
let request;

function internalRoute(url) {
  if (url.origin !== location.origin || !url.pathname.endsWith('.md')) return null;
  const path = url.pathname.replace(/^\/+/, '');
  const chapter = chapters.find(([id, , folder]) => path === `chapters/${folder}/${id}.md`);
  if (chapter && !url.hash) return `#/${chapter[0]}`;
  return `#/page/${encodeURIComponent(path.replace(/\.md$/, ''))}${url.hash}`;
}

function routePage() {
  if (!location.hash.startsWith('#/page/')) return null;
  const route = location.hash.slice('#/page/'.length);
  const hashAt = route.indexOf('#');
  const path = decodeURIComponent(hashAt < 0 ? route : route.slice(0, hashAt));
  return {path: path.endsWith('.md') ? path : `${path}.md`, anchor: hashAt < 0 ? '' : route.slice(hashAt)};
}

function renderNav() {
  const query = search.value.trim().toLowerCase();
  nav.replaceChildren();
  chapters.forEach(([slug, title], index) => {
    if (!`${slug} ${title}`.toLowerCase().includes(query)) return;
    const link = document.createElement('a');
    link.href = `#/${slug}`;
    link.className = 'chapter-link';
    if (index === current) {
      link.classList.add('active');
      link.setAttribute('aria-current', 'page');
    }
    link.innerHTML = `<span class="chapter-number">${slug.slice(0,2)}</span><span class="chapter-name">${title}${completed.has(slug) ? ' ✓' : ''}</span>`;
    nav.append(link);
  });
  $('#chapter-count').textContent = `${nav.childElementCount} chapters`;
  if (!nav.children.length) nav.textContent = 'No matching chapters';
}

function progress() {
  $('#progress-text').textContent = `${completed.size} / ${chapters.length}`;
  $('#progress-bar').style.width = `${100 * completed.size / chapters.length}%`;
  const complete = $('#complete');
  if (complete) complete.textContent = completed.has(chapters[current][0]) ? 'Mark incomplete' : 'Mark complete';
  renderNav();
}

function highlightCode() {
  if (!window.hljs) return;
  for (const code of content.querySelectorAll('pre code:not([data-highlighted])')) {
    if (hljs.getLanguage(code.className.replace('language-', ''))) hljs.highlightElement(code);
  }
}

function drawDiagrams() {
  if (!window.mermaid) return;
  mermaid.initialize({startOnLoad:false, securityLevel:'strict', theme:'neutral'});
  for (const code of content.querySelectorAll('code.language-mermaid')) {
    const diagram = document.createElement('div');
    diagram.className = 'mermaid';
    diagram.textContent = code.textContent;
    const fallback = code.parentElement;
    fallback.replaceWith(diagram);
    mermaid.run({nodes:[diagram]}).catch(() => diagram.replaceWith(fallback));
  }
}

async function openChapter() {
  const page = routePage();
  current = Math.max(0, chapters.findIndex(([slug]) => slug === location.hash.slice(2)));
  const [slug, title, part] = chapters[current];
  const chapterMode = !page;
  search.value = '';
  if (chapterMode) renderNav();
  request?.abort();
  request = new AbortController();
  content.innerHTML = '<div class="loading">Opening chapter…</div>';
  try {
    const path = page?.path || `chapters/${part}/${slug}.md`;
    const response = await fetch(`../${path}`, {signal:request.signal});
    if (!response.ok) throw Error(response.status);
    const text = await response.text();
    const article = document.createElement('article');
    article.className = 'content-inner';
    // Only the bundled course chapters are rendered as trusted Markdown.
    const firstHeading = text.match(/^#\s+(.+)$/m)?.[1] || path.split('/').pop().replace(/\.md$/, '');
    const pageTitle = firstHeading.replace(/^Chapter \d+:\s*/, '');
    const source = text.replace(/^# Chapter \d+: /, '# ').replace(/^## Title and Overview\s*$/m, '');
    article.innerHTML = `<div class="chapter-kicker"><i></i>${chapterMode ? `Chapter ${slug.slice(0,2)}` : 'Course reference'}</div>` + marked.parse(source);
    article.querySelector('h1 + p')?.classList.add('lede');
    for (const link of article.querySelectorAll('a[href]')) {
      const url = new URL(link.getAttribute('href'), response.url);
      link.href = internalRoute(url) || url.href;
    }
    for (const table of article.querySelectorAll('table')) {
      const wrap = document.createElement('div');
      wrap.className = 'table-wrap';
      table.replaceWith(wrap);
      wrap.append(table);
    }
    article.insertAdjacentHTML('beforeend', `<footer class="pager">
      ${chapterMode && current ? `<a href="#/${chapters[current-1][0]}">Previous chapter</a>` : ''}
      ${chapterMode ? '<button id="complete" type="button"></button>' : '<span></span>'}
      ${chapterMode && current+1 < chapters.length ? `<a href="#/${chapters[current+1][0]}">Next chapter</a>` : ''}</footer>`);
    content.replaceChildren(article);
    if (chapterMode) $('#complete').onclick = () => {
      if (completed.has(slug)) completed.delete(slug); else completed.add(slug);
      localStorage.setItem('fde-completed', JSON.stringify([...completed]));
      progress();
    };
    document.title = `${chapterMode ? title : pageTitle} · FDE Masterclass`;
    $('#rail-title').textContent = chapterMode ? title : pageTitle;
    $('#rail-meta').textContent = chapterMode ? ['Engagement craft','Engineering','Data and integration','AI and LLMs','Delivery and capstone'][Number(part[4])-1] : 'Course reference';
    if (chapterMode) progress();
    content.focus({preventScroll:true});
    $('.chapter-link.active')?.scrollIntoView({block:'nearest',inline:'nearest',behavior:'instant'});
    window.scrollTo({top:0,behavior:'instant'});
  } catch (error) {
    if (error.name !== 'AbortError') content.innerHTML = '<div class="empty">This course page could not be opened. Serve the FDE course directory and open /web/.</div>';
    return;
  }
  highlightCode();
  drawDiagrams();
  if (page?.anchor) document.querySelector(page.anchor)?.scrollIntoView();
}

search.oninput = renderNav;
document.addEventListener('keydown', event => {
  if (event.key === '/' && event.target !== search) {
    event.preventDefault();
    search.focus();
  }
  if (event.key === 'Enter' && event.target === search) nav.querySelector('a')?.click();
});
document.body.classList.toggle('dark',localStorage.getItem('fde-theme') === 'dark');
$('#theme').onclick = () => localStorage.setItem('fde-theme', document.body.classList.toggle('dark') ? 'dark' : 'light');
window.addEventListener('hashchange', openChapter);
openChapter();
