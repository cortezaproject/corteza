<template>
  <div class="flex flex-col gap-4">
    <!-- Host : Port -->
    <CFormGroup
      :label="$t('system.email.editor.server.host.label')"
      :description="$t('system.email.editor.server.host.description')"
    >
      <InputGroup>
        <InputText v-model="model.host" placeholder="host.domain.tld" class="flex-1" />
        <InputGroupAddon>:</InputGroupAddon>
        <InputNumber v-model="model.port" :use-grouping="false" class="w-24" />
      </InputGroup>
    </CFormGroup>

    <Divider />

    <!-- User / Password -->
    <CFormSection :columns="2">
      <CFormGroup
        :label="$t('system.email.editor.server.user.label')"
        :description="$t('system.email.editor.server.user.description')"
      >
        <InputText v-model="model.user" autocomplete="off" class="w-full" />
      </CFormGroup>
      <CFormGroup
        :label="$t('system.email.editor.server.password.label')"
        :description="$t('system.email.editor.server.password.description')"
      >
        <InputText v-model="model.pass" type="password" autocomplete="off" class="w-full" />
      </CFormGroup>
    </CFormSection>

    <Divider />

    <!-- From address -->
    <CFormGroup
      :label="$t('system.email.editor.server.from.label')"
      :description="$t('system.email.editor.server.from.description')"
    >
      <InputText v-model="model.from" type="email" class="w-full" />
    </CFormGroup>

    <Divider />

    <!-- TLS -->
    <CFormSection :columns="2">
      <CFormGroup
        :label="$t('system.email.editor.server.tlsServerName.label')"
        :description="$t('system.email.editor.server.tlsServerName.description')"
      >
        <InputText v-model="model.tlsServerName" class="w-full" />
      </CFormGroup>
      <CInputToggleCard
        v-model="model.tlsInsecure"
        :label="$t('system.email.editor.server.tlsInsecure.label')"
        :description="$t('system.email.editor.server.tlsInsecure.description')"
      />
    </CFormSection>
  </div>
</template>

<script setup>
// The outgoing mail server's fields, edited in place on the object given: the
// Email settings screen and the home page's setup wizard both use them.
const model = defineModel({ type: Object, required: true })
</script>
