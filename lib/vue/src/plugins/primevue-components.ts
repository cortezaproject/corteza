import type { App, Plugin } from 'vue'
import CEditorActions from '../components/input/CEditorActions.vue'
import CFormGroup from '../components/input/CFormGroup.vue'
import CFormSection from '../components/input/CFormSection.vue'
import CListDetail from '../components/input/CListDetail.vue'
import CFormList from '../components/input/CFormList.vue'
import CFormItemList from '../components/input/CFormItemList.vue'
import CFormItemContent from '../components/input/CFormItemContent.vue'
import CInputSwitch from '../components/input/CInputSwitch.vue'
import CInputRole from '../components/input/CInputRole.vue'
import CInputToggleCard from '../components/input/CInputToggleCard.vue'
import CCheckbox from '../components/input/CCheckbox.vue'
import CChoiceCard from '../components/input/CChoiceCard.vue'
import CInputChoices from '../components/input/CInputChoices.vue'
import CSegmented from '../components/input/CSegmented.vue'
import CFilterChips from '../components/input/CFilterChips.vue'
import CDialog from '../components/dialog/CDialog.vue'
import CFieldPicker from '../components/input/CFieldPicker.vue'
import CInputModule from '../components/input/CInputModule.vue'
import CInputModuleField from '../components/input/CInputModuleField.vue'
import CExpressionHint from '../components/expression/CExpressionHint.vue'
import CPermissionsButton from '../components/permissions/CPermissionsButton.vue'
import CPermissionsDialog from '../components/permissions/CPermissionsDialog.vue'
import CChip from '../components/chip/CChip.vue'
import CTag from '../components/tag/CTag.vue'
import AutoComplete from 'primevue/autocomplete'
import Accordion from 'primevue/accordion'
import AccordionContent from 'primevue/accordioncontent'
import AccordionHeader from 'primevue/accordionheader'
import AccordionPanel from 'primevue/accordionpanel'
import Avatar from 'primevue/avatar'
import Badge from 'primevue/badge'
import BlockUI from 'primevue/blockui'
import Breadcrumb from 'primevue/breadcrumb'
import Button from 'primevue/button'
import ButtonGroup from 'primevue/buttongroup'
import Card from 'primevue/card'
import Checkbox from 'primevue/checkbox'
import Chip from 'primevue/chip'
import ColorPicker from 'primevue/colorpicker'
import Column from 'primevue/column'
import ConfirmDialog from 'primevue/confirmdialog'
import DataTable from 'primevue/datatable'
import Dialog from 'primevue/dialog'
import DatePicker from 'primevue/datepicker'
import Divider from 'primevue/divider'
import Drawer from 'primevue/drawer'
import FloatLabel from 'primevue/floatlabel'
import Form from '@primevue/forms/form'
import FormField from '@primevue/forms/formfield'
import IconField from 'primevue/iconfield'
import InputIcon from 'primevue/inputicon'
import InputNumber from 'primevue/inputnumber'
import InputText from 'primevue/inputtext'
import InputGroup from 'primevue/inputgroup'
import InputGroupAddon from 'primevue/inputgroupaddon'
import Listbox from 'primevue/listbox'
import Menu from 'primevue/menu'
import Message from 'primevue/message'
import MultiSelect from 'primevue/multiselect'
import Panel from 'primevue/panel'
import Password from 'primevue/password'
import Popover from 'primevue/popover'
import Paginator from 'primevue/paginator'
import RadioButton from 'primevue/radiobutton'

import ProgressBar from 'primevue/progressbar'
import ProgressSpinner from 'primevue/progressspinner'
import Select from 'primevue/select'
import Slider from 'primevue/slider'
import Tab from 'primevue/tab'
import TabList from 'primevue/tablist'
import TabPanel from 'primevue/tabpanel'
import TabPanels from 'primevue/tabpanels'
import Tabs from 'primevue/tabs'
import Tag from 'primevue/tag'
import Textarea from 'primevue/textarea'
import TieredMenu from 'primevue/tieredmenu'
import Toast from 'primevue/toast'
import ToggleSwitch from 'primevue/toggleswitch'
import FileUpload from 'primevue/fileupload'
import { Tooltip } from '../directives/tooltip'

// A filtered dropdown takes the cursor into its search box when it opens.
// Without it the trigger keeps focus and PrimeVue sets the search to each
// key typed there, so a second letter replaces the first. Set on PrimeVue's
// own definitions, so a component that imports them gets it too.
function focusFilterOnOpen(component: unknown) {
  const c = component as { props?: Record<string, unknown> }
  c.props = { ...c.props, autoFilterFocus: { type: Boolean, default: true } }
}

/**
 * Globally registers commonly used PrimeVue components.
 * Install once per app — no per-file imports needed for these components.
 */
export const PrimeVueComponentsPlugin: Plugin = {
  install(app: App) {
    focusFilterOnOpen(Select)
    focusFilterOnOpen(MultiSelect)

    app.component('AutoComplete', AutoComplete)
    app.component('Accordion', Accordion)
    app.component('AccordionContent', AccordionContent)
    app.component('AccordionHeader', AccordionHeader)
    app.component('AccordionPanel', AccordionPanel)
    app.component('Avatar', Avatar)
    app.component('Badge', Badge)
    app.component('Breadcrumb', Breadcrumb)
    app.component('Button', Button)
    app.component('ButtonGroup', ButtonGroup)
    app.component('Card', Card)
    app.component('Checkbox', Checkbox)
    app.component('Chip', Chip)
    app.component('ColorPicker', ColorPicker)
    app.component('Column', Column)
    app.component('ConfirmDialog', ConfirmDialog)
    app.component('DataTable', DataTable)
    app.component('DatePicker', DatePicker)
    app.component('Dialog', Dialog)
    app.component('Divider', Divider)
    app.component('Drawer', Drawer)
    app.component('BlockUI', BlockUI)
    app.component('FloatLabel', FloatLabel)
    app.component('Form', Form)
    app.component('FormField', FormField)
    app.component('IconField', IconField)
    app.component('InputIcon', InputIcon)
    app.component('InputNumber', InputNumber)
    app.component('InputText', InputText)
    app.component('InputGroup', InputGroup)
    app.component('InputGroupAddon', InputGroupAddon)
    app.component('Listbox', Listbox)
    app.component('Menu', Menu)
    app.component('Message', Message)
    app.component('MultiSelect', MultiSelect)
    app.component('Paginator', Paginator)
    app.component('Panel', Panel)
    app.component('Password', Password)

    app.component('Popover', Popover)
    app.component('ProgressBar', ProgressBar)
    app.component('ProgressSpinner', ProgressSpinner)
    app.component('RadioButton', RadioButton)
    app.component('Select', Select)
    app.component('Slider', Slider)
    app.component('Tab', Tab)
    app.component('TabList', TabList)
    app.component('TabPanel', TabPanel)
    app.component('TabPanels', TabPanels)
    app.component('Tabs', Tabs)
    app.component('Tag', Tag)
    app.component('Textarea', Textarea)
    app.component('TieredMenu', TieredMenu)
    app.component('Toast', Toast)
    app.component('ToggleSwitch', ToggleSwitch)
    app.component('FileUpload', FileUpload)

    // Directives
    app.directive('tooltip', Tooltip)

    // @Human shared components
    app.component('CEditorActions', CEditorActions)
    app.component('CFormGroup', CFormGroup)
    app.component('CFormSection', CFormSection)
    app.component('CListDetail', CListDetail)
    app.component('CFormList', CFormList)
    app.component('CFormItemList', CFormItemList)
    app.component('CFormItemContent', CFormItemContent)
    app.component('CInputSwitch', CInputSwitch)
    app.component('CInputRole', CInputRole)
    app.component('CInputToggleCard', CInputToggleCard)
    app.component('CCheckbox', CCheckbox)
    app.component('CChoiceCard', CChoiceCard)
    app.component('CInputChoices', CInputChoices)
    app.component('CSegmented', CSegmented)
    app.component('CFilterChips', CFilterChips)
    app.component('CDialog', CDialog)
    app.component('CFieldPicker', CFieldPicker)
    app.component('CInputModule', CInputModule)
    app.component('CInputModuleField', CInputModuleField)
    app.component('CExpressionHint', CExpressionHint)
    app.component('CPermissionsButton', CPermissionsButton)
    app.component('CPermissionsDialog', CPermissionsDialog)
    app.component('CChip', CChip)
    app.component('CTag', CTag)
  },
}
