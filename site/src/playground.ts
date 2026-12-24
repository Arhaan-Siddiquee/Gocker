const get = (id: string) => document.getElementById(id)!
const stack = get('stack')
const art = stack.parentElement!
const motion = matchMedia('(prefers-reduced-motion: reduce)')
stack.onclick = () => {
  const expanded = art.classList.toggle('expanded')
  stack.setAttribute('aria-pressed', String(expanded))
  art.querySelector('.gesture span')!.textContent = expanded ? 'Click to collapse' : 'Click to expand'
}
stack.onpointermove = (e) => {
  if (motion.matches || e.pointerType === 'touch') return
  const rect = stack.getBoundingClientRect()
  const x = (e.clientX - rect.left) / rect.width - 0.5
  const y = (e.clientY - rect.top) / rect.height - 0.5
  stack.style.transform = 'perspective(900px) rotateX(' + -y * 21 + 'deg) rotateY(' + x * 24 + 'deg)'
}
stack.onpointerleave = () => (stack.style.transform = '')
const buttons = Array.from(document.querySelectorAll<HTMLButtonElement>('[data-command]'))
const states = [true, false, false]
let selected = 0
let resetTimer = 0
function show() {
  const { id, command, port, output } = buttons[selected].dataset
  const running = states[selected]
  buttons.forEach((b, i) => {
    b.setAttribute('aria-pressed', String(i === selected))
    b.classList.toggle('running', states[i])
  })
  get('service').textContent = id!
  get('state').textContent = running ? 'Running' : 'Stopped'
  get('target').textContent = port ? '127.0.0.1:' + port : 'Private'
  const display = document.querySelector('.display')!
  display.classList.toggle('off', !running)
  get('toggle').querySelector('span')!.textContent = running ? 'Stop container' : 'Run container'
  get('command').textContent = command!
  get('result').textContent = running ? output! : 'Stopped · ' + id
  get('copy').classList.remove('copied')
  get('copy').querySelector('span')!.textContent = 'Copy'
  if (!motion.matches)
    document.querySelector('.instance')!.animate(
      [
        { transform: 'scale(.93)', opacity: 0.6 },
        { transform: 'scale(1)', opacity: 1 },
      ],
      { duration: 300 },
    )
}
buttons.forEach(
  (b, i) =>
    (b.onclick = () => {
      selected = i
      show()
    }),
)
get('toggle').onclick = () => {
  states[selected] = !states[selected]
  show()
}
get('reset').onclick = () => {
  selected = 0
  states.splice(0, 3, true, false, false)
  show()
}
get('copy').onclick = async () => {
  const copy = get('copy')
  try {
    await navigator.clipboard.writeText(get('command').textContent!)
    copy.classList.add('copied')
    copy.querySelector('span')!.textContent = 'Copied'
  } catch {
    const range = document.createRange()
    range.selectNodeContents(get('command'))
    getSelection()?.removeAllRanges()
    getSelection()?.addRange(range)
    copy.querySelector('span')!.textContent = 'Select & copy'
  }
  clearTimeout(resetTimer)
  resetTimer = window.setTimeout(() => {
    copy.classList.remove('copied')
    copy.querySelector('span')!.textContent = 'Copy'
  }, 1800)
}
show()
const observer = new IntersectionObserver(
  (entries) =>
    entries.forEach((e) => {
      if (e.isIntersecting) {
        e.target.classList.add('seen')
        observer.unobserve(e.target)
      }
    }),
  { rootMargin: '0px 0px 60px' },
)
document.querySelectorAll('.reveal').forEach((el) => observer.observe(el))
const shots = document.querySelectorAll<HTMLButtonElement>('[data-shot]')
const capture = get('capture') as HTMLAnchorElement
const preview = capture.querySelector('img')!
shots.forEach(
  (b) =>
    (b.onclick = () => {
      shots.forEach((item) => item.setAttribute('aria-pressed', String(item === b)))
      const view = b.dataset.shot!
      capture.href = preview.src = '/' + view + '.webp'
      preview.alt = 'Gocker Desktop ' + view + ' on Ubuntu'
      get('caption').textContent =
        view === 'overview'
          ? 'Follow the network map from a shared bridge to each running service. Check CPU, memory and storage in the inspector.'
          : 'Inspect ports, read live logs or open a container shell. Stop and restart individual services without leaving the workspace.'
      if (!motion.matches)
        preview.animate(
          [
            { opacity: 0.4, transform: 'translateY(8px)' },
            { opacity: 1, transform: 'none' },
          ],
          { duration: 360 },
        )
    }),
)
