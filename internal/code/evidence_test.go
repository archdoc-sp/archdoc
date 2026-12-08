package code

import (
	"strings"
	"testing"
)

// The words a page shows a person — headings, buttons, labels, the attributes a person reads — and the
// keys it asks a translation for, each once; not code, a class name or an expression.
func TestShownWords(t *testing.T) {
	src := []byte(`<script lang="ts">
  import { t } from 'svelte-i18n';
  const label = $t('upload');
</script>
<svelte:head><title>Photos</title></svelte:head>
<h1>Your photos</h1>
<button class="btn" on:click={go}>Select all</button>
<button>{count}</button>
<input placeholder="Search your photos" />
<div class="flex-col">x</div>
<span title="cardHeader">y</span>
<p>{$t('errors.upload_failed')}</p>
<h1>Your photos</h1>
`)
	var got []string
	for _, w := range shownWords(src, "web/src/routes/photos/+page.svelte") {
		got = append(got, w.Value+"@"+w.Prov.String())
	}
	want := []string{"t:upload@web/src/routes/photos/+page.svelte:3", "Photos@web/src/routes/photos/+page.svelte:5",
		"Your photos@web/src/routes/photos/+page.svelte:6", "Select all@web/src/routes/photos/+page.svelte:7",
		"Search your photos@web/src/routes/photos/+page.svelte:9", "t:errors.upload_failed@web/src/routes/photos/+page.svelte:12"}
	if strings.Join(got, " | ") != strings.Join(want, " | ") {
		t.Errorf("shown\n %s\nwant\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// A method's doc comment is the code describing itself: its first sentence, tags and links taken off; a
// label of a word or two is no sentence.
func TestMethodDocComments(t *testing.T) {
	src := []byte(`class AssetService {
  /**
   * Uploads an asset, and queues what reads it. The rest is detail.
   * @param dto what was sent
   */
  @Post()
  upload(dto: Dto) {}

  // helper
  private size() {}

  /** See {@link ServerController.getConfig} for the rules it shares with the server. */
  config() {}
}`)
	f, _ := scriptFacts(src, "a.ts", "TypeScript", 0)
	docs := map[string]string{}
	for _, m := range f.classes[0].Methods {
		docs[m.Name] = m.Doc
	}
	if docs["upload"] != "Uploads an asset, and queues what reads it." || docs["size"] != "" ||
		docs["config"] != "See ServerController.getConfig for the rules it shares with the server." {
		t.Errorf("docs %q", docs)
	}
}
