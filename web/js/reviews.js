/* Customer reviews on the public site. Approved reviews are loaded from the Go
   API and a new review is saved as pending for staff to check. When the API is
   not available (for example the static GitHub Pages preview), the form is
   hidden and a WhatsApp fallback is shown instead. */
(function(){
  "use strict";
  var list=document.getElementById("visitorRevs"),
      composer=document.getElementById("reviewComposer"),
      form=document.getElementById("reviewForm"),
      empty=document.getElementById("visitorEmpty"),
      offline=document.getElementById("reviewOffline"),
      statusEl=document.getElementById("reviewStatus"),
      submitBtn=document.getElementById("reviewSubmit"),
      nameInput=document.getElementById("reviewName"),
      ratingInput=document.getElementById("reviewRating"),
      commentInput=document.getElementById("reviewComment"),
      websiteInput=document.getElementById("reviewWebsite");
  if(!list||!composer||!form)return;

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

  function showOffline(){
    composer.hidden=true;
    list.hidden=true;
    empty.hidden=true;
    if(offline)offline.hidden=false;
  }

  function renderReviews(){
    list.textContent="";
    loadedReviews.forEach(function(review){list.appendChild(reviewCard(review))});
    list.hidden=!loadedReviews.length;
    empty.hidden=!!loadedReviews.length;
  }

  function loadReviews(){
    fetch("/api/v1/reviews",{headers:{Accept:"application/json"},credentials:"same-origin"})
      .then(function(response){
        if(!response.ok)throw new Error("reviews unavailable");
        return response.json();
      })
      .then(function(reviews){
        if(!Array.isArray(reviews))throw new Error("reviews unavailable");
        loadedReviews=reviews;
        renderReviews();
        if(offline)offline.hidden=true;
        composer.hidden=false;
      })
      .catch(showOffline);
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

    submitBtn.disabled=true;
    setStatus("Sending your review\u2026",false);
    fetch("/api/v1/reviews",{
      method:"POST",
      headers:{"Content-Type":"application/json",Accept:"application/json"},
      credentials:"same-origin",
      body:JSON.stringify({name:name,rating:rating,comment:comment,website:websiteInput?websiteInput.value:""})
    }).then(function(response){
      return response.text().then(function(text){
        var data=null;
        try{data=JSON.parse(text)}catch(e){}
        if(!response.ok){
          var message=(data&&data.error)||"Could not send your review. Please try again.";
          throw new Error(message);
        }
        return data;
      });
    }).then(function(){
      form.reset();
      setStatus("Thank you! Your review will appear after we check it.",false);
    }).catch(function(error){
      setStatus(error&&error.message?error.message:"Could not send your review. Please try again.",true);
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
