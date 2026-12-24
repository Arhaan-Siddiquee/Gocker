;(async () => {
  const wait = (ms) => new Promise((resolve) => setTimeout(resolve, ms))
  const find = (selector, fn = () => true) => [...document.querySelectorAll(selector)].find(fn)
  const by = (selector, label) => find(selector, (b) => b.textContent.trim() === label)
  const mark = (s) => window.runtime.WindowSetTitle('Gocker Test ' + s)
  let step = 'startup'
  async function until(label, read) {
    step = label
    mark(label)
    for (let i = 0; i < 140; i++) {
      const value = read()
      if (value) return value
      await wait(300)
    }
    throw Error(label)
  }
  const click = async (label, selector = 'button') =>
    (await until(label, () => by(selector, label))).click()
  const field = (selector, v) => {
    const f = document.querySelector(selector)
    Object.getOwnPropertyDescriptor(Object.getPrototypeOf(f), 'value').set.call(f, v)
    f.dispatchEvent(new Event('input', { bubbles: true }))
    f.dispatchEvent(new Event('change', { bubbles: true }))
  }
  async function submit(title) {
    await click(title, 'form footer button')
    await until('operation', () => document.querySelector('.wide'))
    await click('Done', '.wide button')
  }
  const nav = (label) => click(label, '.navlist button')
  const container = () => find('.resource', (r) => r.querySelector('strong')?.textContent === 'ui-check')
  const action = async (label) =>
    (await until(label, () => container()?.querySelector('[title="' + label + '"]'))).click()
  try {
    await until('ready', () => by('.status', 'Connected'))
    await nav('Settings')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', ctrlKey: true }))
    const search = await until('palette', () => document.querySelector('.palette[open] input'))
    field('.palette input', 'over')
    await until('filtered', () => document.querySelectorAll('.palette button').length === 1)
    const enter = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
    search.dispatchEvent(enter)
    if (!enter.defaultPrevented) throw Error('Enter could reactivate the previous page')
    await until('jump', () => by('h1', 'Overview') && !document.querySelector('.palette[open]'))
    await nav('Images')
    await click('Pull image')
    field('[name=image]', 'docker.io/library/busybox:1.37')
    await submit('Pull image')
    await nav('Volumes')
    await click('Create volume')
    field('[name=name]', 'ui-storage')
    await submit('Create volume')
    await nav('Networks')
    await click('Create network')
    field('[name=name]', 'ui-network')
    await submit('Create network')
    await until('network', () => by('.resource strong', 'ui-network'))
    await nav('Overview')
    await click('Run container')
    field('[name=image]', 'docker.io/library/busybox:1.37')
    field('[name=name]', 'ui-check')
    field('[name=network]', 'ui-network')
    field('[name=env]', 'MSG=ui-ready')
    field('[name=ports]', '17893:8080')
    field('[name=memory]', '128')
    field('[name=command]', "sh -c 'echo $MSG | tee /data/index.html; exec httpd -f -p 8080 -h /data'")
    await click('Add mount')
    field('.box select', 'ui-storage')
    document.querySelectorAll('.box input[type=checkbox]')[1].click()
    field('.box input[placeholder="/data"]', '/data')
    await submit('Run container')
    await until('containers', () =>
      find('.navlist button', (b) => b.textContent.startsWith('Containers')),
    ).then((b) => b.click())
    await until(
      'metrics',
      () => container()?.innerText.includes('RAM ') && !container().innerText.includes('RAM —'),
    )
    await action('Logs')
    await until('stream', () => document.querySelector('.wide pre')?.textContent.includes('ui-ready'))
    await click('Stop following')
    await click('Done', '.wide button')
    await action('Open terminal')
    await until('interactive', () => document.querySelector('.console textarea'))
    await wait(2200)
    mark('type-shell')
    await until('type-shell', () =>
      document.querySelector('.xterm-rows')?.textContent.includes('termverified'),
    )
    await nav('Builds')
    await click('Build image')
    field('[name=image]', 'localhost/ui-test:dev')
    field('input[placeholder="Choose a directory"]', '__CONTEXT__')
    field('[name=args]', 'FLAVOR=gui')
    await submit('Build image')
    await until('built', () =>
      find(
        '.event',
        (b) => b.textContent.includes('localhost/ui-test:dev') && b.textContent.includes('Succeeded'),
      ),
    )
    mark('verified')
  } catch (e) {
    mark('failed-' + step)
  }
})()
