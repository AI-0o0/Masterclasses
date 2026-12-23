const chapters = [
  ['00-setup', 'Setup and costs', '00'], ['01-computers-web', 'Computers and web', '01'],
  ['02-linux-basics', 'Linux basics', '02'], ['03-linux-admin', 'Linux administration', '03'],
  ['04-bash', 'Bash scripting', '04'], ['05-python', 'Python automation', '05'],
  ['06-networking', 'Networking', '06'], ['07-git-basics', 'Git basics', '07'],
  ['08-git-collaboration', 'Git collaboration', '08'], ['09-devops-lifecycle', 'DevOps lifecycle', '09'],
  ['10-web-apps-databases', 'Web apps and databases', '10'], ['11-nginx', 'Nginx proxy', '11'],
  ['12-docker', 'Docker fundamentals', '12'], ['13-production-compose', 'Production Compose', '13'],
  ['14-testing-quality', 'Testing and quality', '14'], ['15-github-actions', 'GitHub Actions', '15'],
  ['16-continuous-delivery', 'Continuous delivery', '16'], ['17-aws-fundamentals', 'AWS fundamentals', '17'],
  ['18-aws-networking', 'AWS networking', '18'], ['19-terraform-basics', 'Terraform basics', '19'],
  ['20-terraform-advanced', 'Advanced Terraform', '20'], ['21-ansible-immutable', 'Ansible and immutable infra', '21'],
  ['22-kubernetes', 'Kubernetes', '22'], ['23-kubernetes-production', 'Kubernetes production', '23'],
  ['24-gitops-argo', 'GitOps with Argo CD', '24'], ['25-deployment-patterns', 'Deployment patterns', '25'],
  ['26-prometheus-grafana', 'Prometheus and Grafana', '26'], ['27-logs-traces-alerting', 'Logs and traces', '27'],
  ['28-devsecops', 'DevSecOps', '28'], ['29-sre-incidents', 'SRE and incidents', '29'],
  ['30-performance-dr-cost', 'Performance and DR', '30'], ['31-platform-career', 'Platform and career', '31'],
  ['32-capstone', 'Capstone', '32'],
  ['33-azure-foundations', 'Azure foundations', '33'], ['34-azure-identity-networking', 'Azure identity and networking', '34'],
  ['35-azure-compute-data', 'Azure compute and data', '35'], ['36-azure-terraform', 'Azure Terraform', '36'],
  ['37-azure-cicd', 'Azure delivery with OIDC', '37'], ['38-azure-operations-capstone', 'Azure operations capstone', '38']
];
const nav = document.querySelector('#chapter-nav');
const content = document.querySelector('#content');
const progressText = document.querySelector('#progress-text');
const progressBar = document.querySelector('#progress-bar');
const railTitle = document.querySelector('#rail-title');
let current = 0;
const languageAliases = { py:'python', sh:'shell', bash:'shell', zsh:'shell', git:'shell', js:'javascript', ts:'typescript', jsonc:'json', yml:'yaml', tf:'hcl', terraform:'hcl', ps:'powershell', psh:'powershell', text:'plaintext', txt:'plaintext', plain:'plaintext' };
const supportedLanguages = new Set(['python','shell','javascript','typescript','json','yaml','sql','dockerfile','nginx','hcl','diff','powershell','plaintext']);
function normalizeLanguage(value) { const key=value.toLowerCase().replace(/^language-/,'').trim(); const language=languageAliases[key]||key; return supportedLanguages.has(language)?language:'plaintext'; }

function escapeHtml(value) { return value.replace(/[&<>"']/g, char => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[char])); }
function inline(value) {
  let out = escapeHtml(value);
  out = out.replace(/`([^`]+)`/g, '<code>$1</code>');
  out = out.replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2" target="_blank" rel="noreferrer">$1</a>');
  out = out.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>').replace(/\*([^*]+)\*/g, '<em>$1</em>');
  return out;
}
function markdown(md) {
  const lines = md.replace(/\r/g, '').split('\n'); let html='', inCode=false, inMermaid=false, codeLanguage='plaintext', code=[], list=null, table=false;
  const closeList = () => { if (list) { html += `</${list}>`; list=null; } };
  for (let i=0;i<lines.length;i++) {
    const line=lines[i];
    if (line.startsWith('```')) {
      if (inCode) {
        const source=code.join('\n');
        html += inMermaid ? `<div class="mermaid">${escapeHtml(source)}</div>` : `<pre><code class="language-${codeLanguage}">${escapeHtml(source)}</code></pre>`;
        code=[]; inCode=false; inMermaid=false; codeLanguage='plaintext';
      } else {
        closeList(); inCode=true; const language=line.slice(3).trim().toLowerCase(); inMermaid=language==='mermaid'; codeLanguage=normalizeLanguage(language);
      }
      continue;
    }
    if (inCode) { code.push(line); continue; }
    if (/^\s*$/.test(line)) { closeList(); if(table){html+='</tbody></table>';table=false;} continue; }
    if (line.startsWith(':::')) continue;
    let match=line.match(/^(#{1,3})\s+(.+)$/); if(match){ closeList(); const level=match[1].length; html += `<h${level}>${inline(match[2])}</h${level}>`; continue; }
    if (/^---+$/.test(line)){closeList();html+='<hr>';continue;}
    if (line.startsWith('> ')){closeList();html+=`<blockquote>${inline(line.slice(2))}</blockquote>`;continue;}
    if (/^\|/.test(line)){ const cells=line.split('|').slice(1,-1).map(x=>x.trim()); if(cells.every(x=>/^[-: ]+$/.test(x))) continue; if(!table){html+='<table><thead><tr>'+cells.map(x=>`<th>${inline(x)}</th>`).join('')+'</tr></thead><tbody>';table=true;} else html+='<tr>'+cells.map(x=>`<td>${inline(x)}</td>`).join('')+'</tr>'; continue; }
    match=line.match(/^\s*[-*]\s+(.+)$/); if(match){ if(list!=='ul'){closeList();html+='<ul>';list='ul';} html+=`<li>${inline(match[1])}</li>`;continue; }
    match=line.match(/^\s*\d+\.\s+(.+)$/); if(match){ if(list!=='ol'){closeList();html+='<ol>';list='ol';} html+=`<li>${inline(match[1])}</li>`;continue; }
    if(line.startsWith('<details')||line.startsWith('</details>')||line.startsWith('<summary')){closeList();html+=line;continue;}
    html += `<p>${inline(line)}</p>`;
  }
  closeList(); if(table)html+='</tbody></table>'; if(inCode){const source=code.join('\n');html+=inMermaid?`<div class="mermaid">${escapeHtml(source)}</div>`:`<pre><code class="language-${codeLanguage}">${escapeHtml(source)}</code></pre>`;} return html;
}
function renderNav(filter='') { nav.innerHTML=''; chapters.forEach((chapter,i)=>{ if(filter && !chapter[1].toLowerCase().includes(filter.toLowerCase())) return; const button=document.createElement('button'); button.className=`chapter-link ${i===current?'active':''}`; button.innerHTML=`<span class="chapter-number">${chapter[2]}</span><span class="chapter-name">${chapter[1]}</span>`; button.onclick=()=>openChapter(i); nav.appendChild(button); }); document.querySelector('#chapter-count').textContent=`${chapters.length} chapters`; }
async function openChapter(index, updateHash=true) { current=index; renderNav(document.querySelector('#search').value); const [slug,title,number]=chapters[index]; if(updateHash) history.replaceState(null,'',`#/${slug}`); content.innerHTML='<div class="loading">Opening chapter...</div>'; try { const response=await fetch(`../chapters/${slug}.md`); if(!response.ok) throw new Error('Chapter not found'); const text=await response.text(); const first=text.match(/^# .+$/m)?.[0].replace(/^# /,'')||title; const intro=text.match(/^\n([^#\n].+)$/m)?.[1]||'Work from a local API toward a monitored production deployment.'; content.innerHTML=`<div class="content-inner"><div class="chapter-kicker"><i></i>Chapter ${number}</div><h1>${inline(first)}</h1><p class="lede">${inline(intro)}</p>${markdown(text.split('\n').slice(1).join('\n'))}</div>`; if(window.hljs) content.querySelectorAll('pre code[class^="language-"]').forEach(block=>window.hljs.highlightElement(block)); if(window.mermaid && content.querySelector('.mermaid')) await window.mermaid.run({nodes:content.querySelectorAll('.mermaid')}); railTitle.textContent=title; progressText.textContent=`${index} / ${chapters.length}`; progressBar.style.width=`${Math.round(index/(chapters.length-1)*100)}%`; content.focus(); } catch(error){ content.innerHTML=`<div class="empty"><h2>Chapter unavailable</h2><p>${escapeHtml(error.message)}. Start the server from the repository root so the chapter files are reachable.</p></div>`; } }
document.querySelector('#search').addEventListener('input', e=>renderNav(e.target.value));
document.querySelector('#theme').addEventListener('click',()=>{document.body.classList.toggle('dark');localStorage.setItem('devops-theme',document.body.classList.contains('dark')?'dark':'light');});
document.addEventListener('keydown',e=>{if(e.key==='/' && document.activeElement.tagName!=='INPUT'){e.preventDefault();document.querySelector('#search').focus();}});
if(localStorage.getItem('devops-theme')==='dark')document.body.classList.add('dark');
const initial=location.hash.slice(2); const index=Math.max(0,chapters.findIndex(c=>c[0]===initial)); renderNav(); openChapter(index,false);
