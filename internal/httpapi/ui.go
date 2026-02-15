package httpapi

const uiHTML = `<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width,initial-scale=1" />
  <title>SalesTracker</title>
  <style>
    body{font-family:system-ui,-apple-system,Segoe UI,Roboto,Arial,sans-serif;max-width:1100px;margin:24px auto;padding:0 12px;line-height:1.3}
    input,select,button{font:inherit;padding:8px}
    table{border-collapse:collapse;width:100%}
    th,td{border-bottom:1px solid #ddd;padding:8px;text-align:left;vertical-align:top}
    small{color:#555}
    .row{display:flex;gap:10px;flex-wrap:wrap;align-items:flex-end}
    .card{border:1px solid #ddd;border-radius:10px;padding:12px;margin-bottom:14px}
    .kpi{display:flex;gap:12px;flex-wrap:wrap}
    .kpi > div{border:1px solid #ddd;border-radius:10px;padding:10px;min-width:140px}
    .danger{color:#b00020}
  </style>
</head>
<body>
  <h1>SalesTracker</h1>

  <div class="card">
    <h2>Добавить запись</h2>
    <form id="createForm">
      <div class="row">
        <label>Тип<br>
          <select name="type">
            <option value="income">income</option>
            <option value="expense" selected>expense</option>
          </select>
        </label>
        <label>Сумма<br><input name="amount" placeholder="120.50" required></label>
        <label>Дата<br><input name="date" type="date" required></label>
        <label>Категория<br><input name="category" placeholder="food" required></label>
        <label>Заметка<br><input name="note" placeholder="optional"></label>
        <button type="submit">Добавить</button>
      </div>
      <p id="createErr" class="danger"></p>
    </form>
  </div>

  <div class="card">
    <h2>Фильтры</h2>
    <div class="row">
      <label>from<br><input id="from" type="date"></label>
      <label>to<br><input id="to" type="date"></label>
      <label>type<br>
        <select id="type">
          <option value="">any</option>
          <option value="income">income</option>
          <option value="expense">expense</option>
        </select>
      </label>
      <label>category<br><input id="category" placeholder="food"></label>
      <label>sort<br>
        <select id="sort">
          <option value="date">date</option>
          <option value="amount">amount</option>
          <option value="category">category</option>
          <option value="type">type</option>
        </select>
      </label>
      <label>order<br>
        <select id="order">
          <option value="desc">desc</option>
          <option value="asc">asc</option>
        </select>
      </label>
      <button id="apply">Применить</button>
      <a id="csv" href="/items/csv">Скачать CSV</a>
    </div>
    <p id="loadErr" class="danger"></p>
  </div>

  <div class="card">
    <h2>Аналитика</h2>
    <div class="kpi">
      <div><div><small>count</small></div><div id="k_count">—</div></div>
      <div><div><small>sum</small></div><div id="k_sum">—</div></div>
      <div><div><small>avg</small></div><div id="k_avg">—</div></div>
      <div><div><small>median</small></div><div id="k_med">—</div></div>
      <div><div><small>p90</small></div><div id="k_p90">—</div></div>
    </div>
  </div>

  <div class="card">
    <h2>Записи</h2>
    <table>
      <thead>
        <tr>
          <th>date</th>
          <th>type</th>
          <th>amount</th>
          <th>category</th>
          <th>note</th>
          <th>id</th>
          <th>actions</th>
        </tr>
      </thead>
      <tbody id="tbody"></tbody>
    </table>
  </div>

<script>
  function qs(id){ return document.getElementById(id); }

  function esc(s){
    // минимальная защита от вставки HTML в UI
    return String(s)
      .replaceAll('&','&amp;')
      .replaceAll('<','&lt;')
      .replaceAll('>','&gt;')
      .replaceAll('"','&quot;')
      .replaceAll("'",'&#39;');
  }

  function buildQuery(){
    const p = new URLSearchParams();
    const from = qs('from').value;
    const to = qs('to').value;
    const type = qs('type').value;
    const category = qs('category').value.trim();
    const sort = qs('sort').value;
    const order = qs('order').value;

    if(from) p.set('from', from);
    if(to) p.set('to', to);
    if(type) p.set('type', type);
    if(category) p.set('category', category);
    if(sort) p.set('sort', sort);
    if(order) p.set('order', order);

    return p.toString();
  }

  async function loadAll(){
    qs('loadErr').textContent = '';
    const query = buildQuery();

    qs('csv').href = '/items/csv' + (query ? ('?' + query) : '');

    // items
    const itemsRes = await fetch('/items' + (query ? ('?' + query) : ''));
    const items = await itemsRes.json();
    if(!itemsRes.ok){
      qs('loadErr').textContent = items.error || 'error';
      return;
    }

    // analytics
    const aRes = await fetch('/analytics' + (query ? ('?' + query) : ''));
    const a = await aRes.json();
    if(!aRes.ok){
      qs('loadErr').textContent = a.error || 'analytics error';
      return;
    }

    qs('k_count').textContent = a.count;
    qs('k_sum').textContent = a.sum;
    qs('k_avg').textContent = a.avg;
    qs('k_med').textContent = a.median;
    qs('k_p90').textContent = a.p90;

    // render items (БЕЗ template literals/backticks)
    const tbody = qs('tbody');
    tbody.innerHTML = '';
    for(const it of items){
      const tr = document.createElement('tr');
      tr.innerHTML =
        '<td>' + esc(it.date) + '</td>' +
        '<td>' + esc(it.type) + '</td>' +
        '<td>' + esc(it.amount) + '</td>' +
        '<td>' + esc(it.category) + '</td>' +
        '<td>' + esc(it.note) + '</td>' +
        '<td><small>' + esc(it.id) + '</small></td>' +
        '<td><button data-del="' + esc(it.id) + '">delete</button></td>';
      tbody.appendChild(tr);
    }

    // bind deletes
    tbody.querySelectorAll('button[data-del]').forEach(btn=>{
      btn.addEventListener('click', async ()=>{
        const id = btn.getAttribute('data-del');
        if(!confirm('Delete item?')) return;
        const res = await fetch('/items/' + encodeURIComponent(id), { method:'DELETE' });
        if(res.status !== 204){
          const j = await res.json().catch(()=>({error:'delete error'}));
          alert(j.error || 'delete error');
        }
        loadAll();
      });
    });
  }

  qs('apply').addEventListener('click', (e)=>{
    e.preventDefault();
    loadAll();
  });

  qs('createForm').addEventListener('submit', async (e)=>{
    e.preventDefault();
    qs('createErr').textContent = '';

    const fd = new FormData(e.target);
    const payload = {
      type: fd.get('type'),
      amount: fd.get('amount'),
      date: fd.get('date'),
      category: fd.get('category'),
      note: fd.get('note')
    };

    const res = await fetch('/items', {
      method: 'POST',
      headers: {'Content-Type':'application/json'},
      body: JSON.stringify(payload)
    });
    const j = await res.json().catch(()=>({error:'bad response'}));
    if(!res.ok){
      qs('createErr').textContent = j.error || 'create error';
      return;
    }

    // оставим дату, остальное чистим
    const currentDate = document.querySelector('input[name="date"]').value;
    e.target.reset();
    document.querySelector('input[name="date"]').value = currentDate;

    loadAll();
  });

  // init date
  const today = new Date().toISOString().slice(0,10);
  document.querySelector('input[name="date"]').value = today;

  loadAll();
</script>
</body>
</html>`
