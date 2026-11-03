export default {
  label: 'Template toolbar (client)',
  description: 'Sits in the template editor toolbar and logs the template',

  triggers({ on }) {
    return on('manual')
      .for('system:template')
      .uiProp('app', 'admin')
      .uiProp('page', 'template/editor')
      .uiProp('slot', 'toolbar')
  },

  exec({ $template }) {
    if (!$template?.templateID) throw new Error('the template editor did not pass its template')
    console.info('Corredor fixture: template toolbar', $template.handle)
  },
}
