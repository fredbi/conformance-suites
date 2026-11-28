// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// The case viewer: case.html#<id> loads cases/<first two digits of id>.js and renders the case it holds.
//
// A shard calls consensusViewer.shard({id: entry, ...}); cases/meta.js calls consensusViewer.setMeta(meta). An entry
// holds facts, answer groups and one row of cells per source: the viewer knows nothing of the grammar. A fact or a cell
// given as a number is the entry of that index in meta.facts or meta.statuses. Every piece of text goes in with
// textContent, since documents hold arbitrary bytes.
(function () {
  'use strict';

  var viewer = { meta: null, shards: {}, loading: {} };
  window.consensusViewer = viewer;

  function root() { return document.getElementById('case'); }

  function el(tag, cls, text) {
    var e = document.createElement(tag);
    if (cls) { e.className = cls; }
    if (text !== undefined && text !== null) { e.textContent = text; }
    return e;
  }

  // The CSS class of a status, as statusClass writes it in Go.
  function cls(status) { return 's-' + status.replace(/[ ,\/]/g, ''); }

  // Only a link inside the report is followed.
  function safeHref(href) { return /^[A-Za-z0-9_.\/#-]+$/.test(href) && href.indexOf('..') < 0 ? href : null; }

  function say(text) {
    var r = root();
    r.replaceChildren(el('p', 'muted', text));
  }

  // lines writes text into parent, a line break for each newline.
  function lines(parent, text) {
    text.split('\n').forEach(function (line, i) {
      if (i > 0) { parent.appendChild(el('br')); }
      parent.appendChild(document.createTextNode(line));
    });
  }

  function details(d) {
    var e = el('details');
    e.appendChild(el('summary', null, d.sum));
    (d.parts || []).forEach(function (p) {
      if (p.p) { e.appendChild(el('p', null, p.p)); }
      if (p.m) { e.appendChild(el('p', 'muted', p.m)); }
      if (p.pre) { e.appendChild(el('pre', null, p.pre)); }
    });
    return e;
  }

  function cell(c) {
    if (typeof c === 'number') { c = { s: c }; }
    var td = el('td', 'name');
    if (c.s !== undefined) {
      var st = viewer.meta.statuses[c.s] || ['unknown'];
      td.appendChild(el('span', cls(st[0]), st[1] || st[0]));
    }
    if (c.t) { lines(td, c.t); }
    if (c.m) {
      td.appendChild(document.createTextNode(' '));
      td.appendChild(el('span', 'muted', c.m));
    }
    if (c.d) { td.appendChild(details(c.d)); }
    return td;
  }

  function facts(list) {
    var t = el('table');
    list.forEach(function (f) {
      if (typeof f === 'number') { f = viewer.meta.facts[f] || { k: '?' }; }
      var tr = el('tr');
      var k = el('td', 'name');
      var href = f.href && safeHref(f.href);
      if (href) {
        var a = el('a', null, f.k);
        a.href = href;
        k.appendChild(a);
      } else {
        k.textContent = f.k;
      }
      var v = el('td', 'name');
      v.appendChild(f.code ? el('code', null, f.v || '') : document.createTextNode(f.v || ''));
      if (f.m) { v.appendChild(el('span', 'muted', f.m)); }
      tr.appendChild(k);
      tr.appendChild(v);
      t.appendChild(tr);
    });
    return t;
  }

  function render(c) {
    var meta = viewer.meta;
    var r = root();
    r.replaceChildren();
    document.title = c.name + ' - ' + meta.title;

    r.appendChild(el('h1', null, c.name));
    if (c.sub) { r.appendChild(el('p', 'muted', c.sub)); }
    r.appendChild(el('h2', null, 'Document'));
    r.appendChild(el('pre', null, c.doc));
    r.appendChild(el('h2', null, 'Corpus'));
    r.appendChild(facts(c.facts || []));

    r.appendChild(el('h2', null, 'Answer groups'));
    (c.groups || []).forEach(function (g) {
      var h = el('h3', null, g.q);
      if (g.split) {
        h.appendChild(document.createTextNode(' '));
        h.appendChild(el('span', 's-split', 'split'));
      }
      r.appendChild(h);
      if (!g.g || g.g.length === 0) {
        r.appendChild(el('p', 'muted', 'No source answered.'));
        return;
      }
      g.g.forEach(function (a) {
        var p = el('p');
        p.appendChild(el('b', null, a.s.join(' ')));
        r.appendChild(p);
        r.appendChild(el('pre', null, a.a));
      });
    });

    r.appendChild(el('h2', null, 'Each parser'));
    var wrap = el('div', 'wrap');
    var t = el('table');
    var head = el('tr');
    ['parser'].concat(meta.columns).forEach(function (h) { head.appendChild(el('th', 'name', h)); });
    t.appendChild(head);
    (c.rows || []).forEach(function (row, i) {
      var tr = el('tr');
      tr.appendChild(el('td', 'name', meta.sources[i]));
      row.forEach(function (x) { tr.appendChild(cell(x)); });
      t.appendChild(tr);
    });
    wrap.appendChild(t);
    r.appendChild(wrap);
  }

  function load(key) {
    if (viewer.loading[key]) { return; }
    viewer.loading[key] = true;
    var s = document.createElement('script');
    s.src = 'cases/' + key + '.js';
    s.onerror = function () { say('The cases file ' + s.src + ' could not be read.'); };
    document.head.appendChild(s);
  }

  function show() {
    var id = decodeURIComponent(location.hash.slice(1));
    if (!/^[0-9a-f]{16}$/.test(id)) {
      say('No case is named: follow a link from a list of cases.');
      return;
    }
    if (!viewer.meta) { return; }
    var key = id.slice(0, 2);
    var shard = viewer.shards[key];
    if (!shard) {
      load(key);
      return;
    }
    if (!Object.prototype.hasOwnProperty.call(shard, id)) {
      say('This report holds no case ' + id + '.');
      return;
    }
    render(shard[id]);
    window.scrollTo(0, 0);
  }

  viewer.setMeta = function (meta) { viewer.meta = meta; show(); };
  viewer.shard = function (cases) {
    var key;
    for (key in cases) {
      if (Object.prototype.hasOwnProperty.call(cases, key)) {
        viewer.shards[key.slice(0, 2)] = cases;
        break;
      }
    }
    show();
  };

  window.addEventListener('hashchange', show);
}());
