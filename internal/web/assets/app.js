// The only script of the panel: theme switch, copy buttons, and the helpers of the "add a website" form.
// Nothing is fetched and nothing is sent. Without the script the form still works: the server then picks the account
// name from the domain and makes a random password itself.

var SECOND_LEVEL = ['co', 'com', 'net', 'org', 'gov', 'edu', 'ac'];

// The same rule as siteUserFrom in siteuser.go, so the form shows what the server would choose:
// the top-level domain and a leading "www." go, so "acme.io" gives "acme" and "blog.example.com" gives "blog-example".
function deriveUser(value, reserved) {
  var host = (value.trim().split(/[\s,]+/)[0] || '').toLowerCase().replace(/^www\./, '');
  var labels = host.split('.');
  if (labels.length >= 2) {
    var tld = labels.pop();
    if (tld.length === 2 && labels.length >= 2 && SECOND_LEVEL.indexOf(labels[labels.length - 1]) >= 0) labels.pop();
  }
  var u = labels.join('-').replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
  if (!u) return 'site';
  if (/^[0-9]/.test(u)) u = 'u' + u;
  if (u.length > 32) u = u.slice(0, 32).replace(/-+$/, '');
  if (reserved.indexOf(u) >= 0 || u.indexOf('systemd-') === 0) u = u.slice(0, 28).replace(/-+$/, '') + '-web';
  return u;
}

function randomPassword() {
  var alphabet = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789', out = '';
  var bytes = new Uint8Array(24);
  crypto.getRandomValues(bytes);
  for (var i = 0; i < bytes.length; i++) out += alphabet[bytes[i] % alphabet.length];
  return out;
}

// Typing a domain fills in the account name until the person edits that field themselves.
document.addEventListener('input', function (e) {
  var user = document.querySelector('[data-user]');
  if (!user) return;
  if (e.target.matches('[data-hosts]') && !user.dataset.touched) {
    user.value = deriveUser(e.target.value, (user.getAttribute('data-reserved') || '').split(','));
  } else if (e.target === user) {
    user.dataset.touched = '1';
  }
});

// The details of WordPress are asked only when WordPress is chosen. They are required only while shown, because a browser refuses to
// send a form that has a required field it is hiding.
function syncApp(sel) {
  var form = sel.closest('form'), box = form && form.querySelector('[data-app-wp]');
  if (!box) return;
  var wp = sel.value === 'wordpress';
  box.hidden = !wp;
  box.querySelectorAll('[data-app-req]').forEach(function (f) { f.required = wp; });
}
document.addEventListener('change', function (e) {
  if (e.target.matches('[data-app-select]')) syncApp(e.target);
});
document.querySelectorAll('[data-app-select]').forEach(syncApp);

// A random password is put in the field when the form opens, and again each time the link is used.
document.querySelectorAll('[data-password]').forEach(function (field) {
  if (!field.value) field.value = randomPassword();
});

// Copies text to the clipboard. The panel is served over HTTPS, where the clipboard API works; a page opened in a way that
// hides it falls back to selecting a hidden box and asking the browser to copy.
function copyText(text) {
  if (navigator.clipboard && window.isSecureContext) return navigator.clipboard.writeText(text);
  return new Promise(function (ok, fail) {
    var box = document.createElement('textarea');
    box.value = text;
    box.setAttribute('readonly', '');
    box.className = 'sr-only';
    document.body.appendChild(box);
    box.select();
    var done = false;
    try { done = document.execCommand('copy'); } catch (_) {}
    document.body.removeChild(box);
    if (done) ok(); else fail();
  });
}

// The menu under the name of the signed-in person: the button opens it, a press anywhere else or Escape closes it, and the
// arrow keys move between its entries.
function setMenu(menu, open) {
  var panel = menu.querySelector('[data-menu-panel]'), button = menu.querySelector('[data-menu-button]');
  panel.hidden = !open;
  button.setAttribute('aria-expanded', open ? 'true' : 'false');
  if (open) { var first = panel.querySelector('[role^=menuitem]'); if (first) first.focus(); }
}
document.addEventListener('click', function (e) {
  var button = e.target.closest('[data-menu-button]');
  document.querySelectorAll('[data-menu]').forEach(function (menu) {
    if (button && menu.contains(button)) setMenu(menu, menu.querySelector('[data-menu-panel]').hidden);
    else if (!menu.contains(e.target)) setMenu(menu, false);
  });
});
document.addEventListener('keydown', function (e) {
  var menu = e.target.closest && e.target.closest('[data-menu]');
  if (!menu) return;
  var panel = menu.querySelector('[data-menu-panel]');
  if (e.key === 'Escape' && !panel.hidden) {
    setMenu(menu, false);
    menu.querySelector('[data-menu-button]').focus();
  } else if ((e.key === 'ArrowDown' || e.key === 'ArrowUp') && !panel.hidden) {
    var items = Array.prototype.slice.call(panel.querySelectorAll('[role^=menuitem]'));
    var at = items.indexOf(document.activeElement);
    items[(at + (e.key === 'ArrowDown' ? 1 : items.length - 1)) % items.length].focus();
    e.preventDefault();
  }
});

document.addEventListener('click', function (e) {
  var gen = e.target.closest('[data-gen-password]');
  if (gen) {
    document.getElementById(gen.getAttribute('data-gen-password')).value = randomPassword();
    return;
  }
  var eye = e.target.closest('[data-toggle-pw]');
  if (eye) { // the show/hide button of a password field: the field's id is in the attribute
    var field = document.getElementById(eye.getAttribute('data-toggle-pw'));
    var show = field.type === 'password';
    field.type = show ? 'text' : 'password';
    eye.textContent = eye.getAttribute(show ? 'data-hide' : 'data-show');
    eye.setAttribute('aria-pressed', show ? 'true' : 'false');
    return;
  }
  if (e.target.closest('[data-history-back]')) { // "back" on the page for a missing address; without history it leaves the link to "/"
    if (history.length > 1) { history.back(); e.preventDefault(); }
    return;
  }
  var toggle = e.target.closest('[data-theme-toggle]');
  if (toggle) {
    var dark = !document.documentElement.classList.contains('dark');
    document.documentElement.classList.toggle('dark', dark);
    try { localStorage.setItem('mcp-theme', dark ? 'dark' : 'light'); } catch (_) {}
    return;
  }
  var copy = e.target.closest('[data-copy]');
  if (copy) {
    copyText(copy.getAttribute('data-copy')).then(function () {
      var status = copy.querySelector('[data-copy-status]');
      if (status) { // a chip: the check mark shows for a moment, and a screen reader hears the words
        copy.classList.add('is-copied');
        status.textContent = copy.getAttribute('data-copied') || 'OK';
        setTimeout(function () { copy.classList.remove('is-copied'); status.textContent = ''; }, 1500);
        return;
      }
      var before = copy.textContent; // a plain button: its own words change for a moment
      copy.textContent = copy.getAttribute('data-copied') || 'OK';
      setTimeout(function () { copy.textContent = before; }, 1500);
    }, function () {});
  }
});

// The notice of a new release. It is drawn hidden and shown here unless this browser closed it for that very release; closing it
// remembers the version, so the next release shows it again. Once the panel runs the release, the server no longer draws it at all.
(function () {
  var box = document.querySelector('[data-up-float]');
  if (!box) return;
  var v = box.getAttribute('data-version');
  var closed = null;
  try { closed = localStorage.getItem('mcp-up-closed'); } catch (_) {}
  if (closed !== v) box.hidden = false;
  var btn = box.querySelector('[data-up-close]');
  if (btn) btn.addEventListener('click', function () {
    box.hidden = true;
    try { localStorage.setItem('mcp-up-closed', v); } catch (_) {}
  });
})();

// The page that opens the database browser has one link; it is followed at once. The link stays on the page for a browser
// that does not run this script, or for somebody who wants to open it again.
(function () {
  var go = document.querySelector('[data-autonav]');
  if (go) setTimeout(function () { location.href = go.href; }, 50);
})();

// The search box of the off-site storage list hides the storage whose name does not match. Without the script every storage stays shown.
document.querySelectorAll('[data-cld-search]').forEach(function (box) {
  var list = document.querySelector('[data-cld-list]');
  if (!list) return;
  var empty = list.querySelector('[data-cld-empty]');
  box.addEventListener('input', function () {
    var words = box.value.toLowerCase().split(/\s+/).filter(Boolean), shown = 0;
    list.querySelectorAll('[data-cld-item]').forEach(function (item) {
      var text = (item.getAttribute('data-cld-item') + ' ' + item.querySelector('summary').textContent).toLowerCase();
      var hit = words.every(function (w) { return text.indexOf(w) >= 0; });
      item.hidden = !hit;
      if (hit) shown++;
    });
    if (empty) empty.hidden = shown > 0;
  });
});
// Command palette (Ctrl/Cmd+K): a small shadcn-style dialog that lists the pages of the main menu.
// It reads the links already on the page, so there is no second list of routes to keep in step.
(function () {
  var dialog = document.querySelector('[data-command-dialog]');
  if (!dialog) return;
  var input = dialog.querySelector('[data-command-input]');
  var list = dialog.querySelector('[data-command-list]');
  var links = Array.prototype.map.call(document.querySelectorAll('.app-nav a.nav-link'), function (a) {
    return { href: a.getAttribute('href'), label: (a.textContent || '').trim(), icon: a.querySelector('svg') ? a.querySelector('svg').outerHTML : '' };
  });
  var active = 0;

  function draw() {
    var q = (input.value || '').trim().toLowerCase();
    var found = links.filter(function (x) { return !q || x.label.toLowerCase().indexOf(q) >= 0; });
    active = 0;
    list.innerHTML = found.length ? found.map(function (x, i) {
      return '<a class="ui-command-item' + (i === 0 ? ' bg-accent' : '') + '" href="' + x.href + '" data-command-index="' + i + '">' + x.icon + '<span>' + x.label + '</span></a>';
    }).join('') : '<p class="ui-command-empty">No matching page.</p>';
  }

  function open() {
    dialog.hidden = false;
    input.value = '';
    draw();
    input.focus();
  }
  function close() { dialog.hidden = true; }
  function move(n) {
    var items = list.querySelectorAll('[data-command-index]');
    if (!items.length) return;
    active = (active + n + items.length) % items.length;
    for (var i = 0; i < items.length; i++) items[i].classList.toggle('bg-accent', i === active);
    items[active].scrollIntoView({ block: 'nearest' });
  }

  document.addEventListener('keydown', function (e) {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); open(); }
    else if (e.key === 'Escape' && !dialog.hidden) { e.preventDefault(); close(); }
    else if (!dialog.hidden && e.key === 'ArrowDown') { e.preventDefault(); move(1); }
    else if (!dialog.hidden && e.key === 'ArrowUp') { e.preventDefault(); move(-1); }
    else if (!dialog.hidden && e.key === 'Enter') {
      var first = list.querySelector('[data-command-index]');
      if (first) { e.preventDefault(); window.location.href = first.getAttribute('href'); }
    }
  });
  var opener = document.querySelector('[data-command-open]');
  if (opener) opener.addEventListener('click', open);
  dialog.querySelector('[data-command-close]').addEventListener('click', close);
  input.addEventListener('input', draw);
  list.addEventListener('click', function (e) { if (e.target.closest('[data-command-index]')) close(); });
})();