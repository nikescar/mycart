<script lang="ts">
  import FormInput from '$lib/components/FormInput.svelte'
  import FormButton from '$lib/components/FormButton.svelte'

  let { oauth = $bindable({ github: { enabled: false, client_id: '', client_secret: '' }, google: { enabled: false, client_id: '', client_secret: '' } }) } = $props<{
    oauth: { github: { enabled: boolean; client_id: string; client_secret: string }; google: { enabled: boolean; client_id: string; client_secret: string } }
  }>()
</script>

<div class="space-y-6">
  <div class="border-4 border-black bg-white p-6">
    <div class="mb-4 flex items-center justify-between">
      <h3 class="text-xl font-black uppercase">GitHub OAuth</h3>
      <label class="flex items-center gap-2">
        <input type="checkbox" bind:checked={oauth.github.enabled} class="h-5 w-5" />
        <span class="font-bold">Enabled</span>
      </label>
    </div>

    <div class="space-y-4">
      <FormInput
        label="Client ID"
        name="github_client_id"
        bind:value={oauth.github.client_id}
        placeholder="GitHub OAuth App Client ID"
      />
      <FormInput
        label="Client Secret"
        name="github_client_secret"
        type="password"
        bind:value={oauth.github.client_secret}
        placeholder="GitHub OAuth App Client Secret"
      />
    </div>
  </div>

  <div class="border-4 border-black bg-white p-6">
    <div class="mb-4 flex items-center justify-between">
      <h3 class="text-xl font-black uppercase">Google OAuth</h3>
      <label class="flex items-center gap-2">
        <input type="checkbox" bind:checked={oauth.google.enabled} class="h-5 w-5" />
        <span class="font-bold">Enabled</span>
      </label>
    </div>

    <div class="space-y-4">
      <FormInput
        label="Client ID"
        name="google_client_id"
        bind:value={oauth.google.client_id}
        placeholder="Google OAuth Client ID"
      />
      <FormInput
        label="Client Secret"
        name="google_client_secret"
        type="password"
        bind:value={oauth.google.client_secret}
        placeholder="Google OAuth Client Secret"
      />
    </div>
  </div>

  <p class="text-sm text-gray-600">
    Enabled providers appear as sign-in options on the customer cabinet login page.
    Leave disabled if not using OAuth login.
  </p>
</div>
