/* Customer reviews on the public site.

   Two backends are supported:
   - Supabase on the live GitHub Pages site. The project URL and anon key are
     set in js/reviews-config.js. The anon key is public; row-level security in
     the database only allows reading approved reviews and inserting a new one.
   - The Go API on a self-hosted deployment. When the config is empty this
     script uses /api/v1/reviews, which saves each review as pending for staff
     to approve. */
(function(){
  "use strict";
  var list=document.getElementById("visitorRevs"),
      composer=document.getElementById("reviewComposer"),
      form=document.getElementById("reviewForm"),
      empty=document.getElementById("visitorEmpty"),
      unavailable=document.getElementById("reviewUnavailable"),
      statusEl=document.getElementById("reviewStatus"),
      submitBtn=document.getElementById("reviewSubmit"),
      nameInput=document.getElementById("reviewName"),
      ratingInput=document.getElementById("reviewRating"),
      commentInput=document.getElementById("reviewComment"),
      websiteInput=document.getElementById("reviewWebsite");
  if(!list||!composer||!form)return;

  var config=window.AQUAMOR_REVIEWS||{},
      supabaseUrl=(config.supabaseUrl||"").replace(/\/+$/,""),
      supabaseKey=config.supabaseAnonKey||"",
      useSupabase=!!(supabaseUrl&&supabaseKey);

  var loadedReviews=[];

  function lang(){return window.LANG==="sw"?"sw":"en"}
  function translate(key){
    var sw=window.__sw;
    return lang()==="sw"&&sw&&sw[key]?sw[key]:key;
  }
  function monthFmt(){
    return new Intl.DateTimeFormat(lang()==="sw"?"sw-KE":"en-GB",{month:"long",year:"numeric",timeZone:"Africa/Nairobi"});
  }

  function setStatus(text,isError){
    if(!statusEl)return;
    statusEl.textContent=text||"";
    statusEl.classList.toggle("error",!!isError);
  }

  function starText(rating){
    var text="";
    for(var i=1;i<=5;i++)text+=i<=rating?"\u2605":"\u2606";
    return text;
  }

  function reviewCard(review){
    var card=document.createElement("figure");
    card.className="rev";

    var stars=document.createElement("span");
    stars.className="revstars";
    stars.textContent=starText(review.rating);
    stars.setAttribute("role","img");
    stars.setAttribute("aria-label",translate(review.rating+" out of 5 stars"));
    card.appendChild(stars);

    var quote=document.createElement("p");
    quote.textContent="\u201c"+review.comment+"\u201d";
    card.appendChild(quote);

    var footer=document.createElement("footer");
    footer.appendChild(document.createTextNode(review.customer_name+" \u00b7 "));
    var credit=document.createElement("span");
    credit.textContent="Website review";
    footer.appendChild(credit);
    var date=new Date(review.created_at);
    if(review.created_at&&!isNaN(date.getTime())){
      var time=document.createElement("time");
      time.dateTime=review.created_at;
      time.textContent=monthFmt().format(date);
      footer.appendChild(document.createTextNode(" \u00b7 "));
      footer.appendChild(time);
    }
    card.appendChild(footer);
    return card;
  }

  function showUnavailable(){
    composer.hidden=true;
    list.hidden=true;
    empty.hidden=true;
    if(unavailable)unavailable.hidden=false;
  }

  function renderReviews(){
    var fragment=document.createDocumentFragment();
    loadedReviews.forEach(function(review){fragment.appendChild(reviewCard(review))});
    list.textContent="";
    list.appendChild(fragment);
    list.hidden=!loadedReviews.length;
    empty.hidden=!!loadedReviews.length;
  }

  function fetchReviews(){
    if(useSupabase){
      var url=supabaseUrl+"/rest/v1/reviews?select=id,customer_name,rating,comment,created_at"+
              "&status=eq.approved&order=created_at.desc&limit=50";
      return fetch(url,{headers:{
        "apikey":supabaseKey,
        "Authorization":"Bearer "+supabaseKey,
        "Accept":"application/json"
      }}).then(function(response){
        if(!response.ok)throw new Error("reviews unavailable");
        return response.json();
      });
    }
    return fetch("/api/v1/reviews",{headers:{Accept:"application/json"},credentials:"same-origin"})
      .then(function(response){
        if(!response.ok)throw new Error("reviews unavailable");
        return response.json();
      });
  }

  function loadReviews(){
    return fetchReviews().then(function(reviews){
      if(!Array.isArray(reviews))throw new Error("reviews unavailable");
      loadedReviews=reviews;
      renderReviews();
      if(unavailable)unavailable.hidden=true;
      composer.hidden=false;
    }).catch(showUnavailable);
  }

  function reviewError(){
    return "Could not send your review. Please try again.";
  }

  function successMessage(){
    return useSupabase
      ? "Thank you! Your review has been posted."
      : "Thank you! Your review will appear after we check it.";
  }

  function postSupabaseReview(name,rating,comment){
    return fetch(supabaseUrl+"/rest/v1/reviews",{
      method:"POST",
      headers:{
        "apikey":supabaseKey,
        "Authorization":"Bearer "+supabaseKey,
        "Content-Type":"application/json",
        "Accept":"application/json",
        "Prefer":"return=minimal"
      },
      body:JSON.stringify({customer_name:name,rating:rating,comment:comment})
    }).then(function(response){
      if(!response.ok)throw new Error(reviewError());
    });
  }

  function postGoReview(name,rating,comment){
    return fetch("/api/v1/reviews",{
      method:"POST",
      headers:{"Content-Type":"application/json",Accept:"application/json"},
      credentials:"same-origin",
      body:JSON.stringify({name:name,rating:rating,comment:comment,website:websiteInput?websiteInput.value:""})
    }).then(function(response){
      return response.text().then(function(text){
        var data=null;
        try{data=JSON.parse(text)}catch(e){}
        if(!response.ok){
          var message=(data&&data.error)||reviewError();
          throw new Error(message);
        }
        return data;
      });
    });
  }

  function sendReview(){
    var name=nameInput.value.trim();
    var rating=Number(ratingInput.value);
    var comment=commentInput.value.trim();
    if(name.length<2){
      setStatus("Please enter your name.",true);
      nameInput.focus();
      return;
    }
    if(!(rating>=1&&rating<=5)){
      setStatus("Please choose a rating from 1 to 5 stars.",true);
      ratingInput.focus();
      return;
    }
    if(comment.length<5){
      setStatus("Please write a short review (at least 5 characters).",true);
      commentInput.focus();
      return;
    }

    // A real visitor leaves the hidden "website" field empty. A filled field is
    // a bot; pretend the review was accepted so it does not try again.
    if(websiteInput&&websiteInput.value.trim()){
      form.reset();
      setStatus(successMessage(),false);
      return;
    }

    submitBtn.disabled=true;
    setStatus("Sending your review\u2026",false);
    var request=useSupabase?postSupabaseReview(name,rating,comment):postGoReview(name,rating,comment);
    request.then(function(){
      form.reset();
      setStatus(successMessage(),false);
      // Reviews are published immediately on the Supabase-backed live site, so
      // reload the list to show the new card. On the Go API the review stays
      // pending until staff approve it.
      if(useSupabase)loadReviews();
    }).catch(function(error){
      setStatus(error&&error.message?error.message:reviewError(),true);
    }).then(function(){
      submitBtn.disabled=false;
    });
  }

  form.addEventListener("submit",function(event){
    event.preventDefault();
    sendReview();
  });

  // Re-render the existing cards so dates and the star labels follow the
  // language switch without another network request.
  document.addEventListener("aquamor:lang",function(){
    if(loadedReviews.length)renderReviews();
  });

  loadReviews();
})();
