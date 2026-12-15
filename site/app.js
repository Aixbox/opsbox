const $ = selector => document.querySelector(selector);
const en = document.documentElement.lang === 'en';
const motion = matchMedia('(prefers-reduced-motion: reduce)');
const toggle = $('.motion');
let animated;
function setMotion(enabled) {
  animated = enabled;
  document.body.classList.toggle('still', !animated);
  toggle.setAttribute('aria-pressed', String(animated));
  toggle.title = animated ? (en ? 'Pause motion' : '暂停动画') : (en ? 'Play motion' : '播放动画');
}
toggle.onclick = () => setMotion(!animated);
motion.onchange = () => setMotion(!motion.matches);
setMotion(!motion.matches);

const machine = $('.machine');
machine.onpointermove = event => {
  if (!animated || event.pointerType !== 'mouse') return;
  const rect = machine.getBoundingClientRect();
  const x = (event.clientX - rect.left) / rect.width - .5;
  const y = (event.clientY - rect.top) / rect.height - .5;
  machine.style.setProperty('--lift', `translate(${x * 4}%, ${y * 2 - 3}%) rotate(${x * 4}deg)`);
};
machine.onpointerleave = () => machine.style.removeProperty('--lift');

let observe;
function trackSections() {
  observe?.disconnect();
  const line = Math.round(innerHeight * .35);
  observe = new IntersectionObserver(entries => {
    for (const entry of entries) {
      entry.target.classList.toggle('visible', entry.isIntersecting);
      const link = $(`nav a[href="#${entry.target.id}"]`);
      if (link) {
        if (entry.isIntersecting) link.setAttribute('aria-current', 'location');
        else link.removeAttribute('aria-current');
      }
    }
  }, { rootMargin: `-${line}px 0px -${innerHeight - line - 1}px` });
  document.querySelectorAll('main section').forEach(section => observe.observe(section));
}
trackSections();
window.addEventListener('resize', trackSections);

const menu = $('#menu');
const nav = $('nav');

function setMenu(open) {
  menu.setAttribute('aria-expanded', String(open));
  nav.classList.toggle('open', open);
}
menu.onclick = event => {
  setMenu(!nav.classList.contains('open'));
  if (!event.detail && nav.classList.contains('open')) nav.querySelector('a').focus();
};
document.addEventListener('click', event => {
  if (!menu.contains(event.target)) setMenu(false);
});
document.addEventListener('keydown', event => {
  if (event.key === 'Escape' && nav.classList.contains('open')) {
    setMenu(false);
    menu.focus();
  }
});
$('.locale').onclick = event => {
  event.currentTarget.hash = location.hash;
};

const dialog = $('dialog');
const movie = $('video');
$('.movie').onclick = event => {
  event.preventDefault();
  dialog.showModal();
  if (!movie.src) {
    movie.poster = movie.dataset.poster;
    movie.src = event.currentTarget.href;
  }
  movie.play().catch(() => {}); // Native controls remain available if autoplay is denied.
};
$('dialog button').onclick = () => dialog.close();
dialog.onclick = event => {
  if (event.target === dialog) dialog.close();
};
dialog.onclose = () => movie.pause();

// Keep all three simulated commands in the page. No remote execution or API calls.
const choices = document.querySelectorAll('.choices button');
const shell = $('.console');
const approve = $('#approve');
const reject = $('#reject');
const reset = $('#reset');
let scenario;

function review(state) {
  const pending = state === 'pending';
  const messages = en ? {
    pending: ['Pending', 'Request submitted. Waiting for approval…'],
    done: ['Approved', `Logged: success · ${scenario.output}`],
    denied: ['Rejected', 'Logged: rejected · No command executed'],
  } : {
    pending: ['待批准', '请求已提交，等待本机审批…'],
    done: ['已批准', `执行日志：成功 · ${scenario.output}`],
    denied: ['已拒绝', '执行日志：已拒绝 · 未执行命令'],
  };
  shell.dataset.state = state;
  $('#status').textContent = messages[state][0];
  $('.reply').textContent = messages[state][1];
  approve.hidden = reject.hidden = !pending;
  reset.hidden = pending;
  if (animated) {
    $('.reply').animate([{ opacity: 0, transform: 'translateY(-6px)' }, { opacity: 1, transform: 'none' }], { duration: 330 });
  }
}

function selectExample(button) {
  for (const option of choices) option.setAttribute('aria-pressed', String(button === option));
  scenario = button.dataset;
  $('.mobile-detail').textContent = button.querySelector('.detail').textContent;
  $('#host').textContent = scenario.target;
  $('#operation').textContent = scenario.command;
  $('#request').textContent = `${scenario.cli} ${scenario.target} -- ${scenario.command}`;
  review('pending');
  if (animated) {
    $('.cmd').animate([{ clipPath: 'inset(0 100% 0 0)' }, { clipPath: 'inset(0)' }], { duration: 540, easing: 'steps(32)' });
  }
}
for (const button of choices) button.onclick = () => selectExample(button);
selectExample(choices[0]);
approve.onclick = () => { review('done'); reset.focus({ preventScroll: true }); };
reject.onclick = () => { review('denied'); reset.focus({ preventScroll: true }); };
reset.onclick = () => { selectExample($('.choices [aria-pressed=true]')); reject.focus({ preventScroll: true }); };
