/* Public settings for website reviews.

   The live GitHub Pages site stores reviews in Supabase, because GitHub Pages
   cannot run the Go API. Fill in both values from the Supabase project
   (Project Settings > API). The anon key is public; row-level security in the
   database only allows reading approved reviews and inserting a new one.

   Leave both values empty on a self-hosted deployment; the review form will
   then use the Go API at /api/v1/reviews. */
window.AQUAMOR_REVIEWS = {
  supabaseUrl: "https://cwjbafpllkjwdimwwhcm.supabase.co",
  supabaseAnonKey: "sb_publishable_zJ3wrvzLviwU1UE6CtCR8A_U8qWxo6c"
};
