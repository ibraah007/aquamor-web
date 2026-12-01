/* Fading photo backgrounds (.bg), gallery filters and the enlarge (lightbox) view. */
(function(){
  try{
    var calm=window.matchMedia&&matchMedia("(prefers-reduced-motion: reduce)").matches;
    // Only the first photo of each banner is downloaded with the page. The
    // others keep their sources in data-src/data-srcset so a phone does not pay
    // for photos it never sees; each one loads just before it is shown and the
    // current photo stays on screen until the next one is ready.
    function load(pic){
      if(pic._loading)return pic._loading;
      var src=pic.querySelector("source[data-srcset]"),img=pic.querySelector("img");
      pic._loading=new Promise(function(resolve){
        if(!img){resolve();return}
        img.addEventListener("load",resolve,{once:true});
        img.addEventListener("error",resolve,{once:true});
        if(src&&src.hasAttribute("data-srcset")){src.srcset=src.getAttribute("data-srcset");src.removeAttribute("data-srcset")}
        if(img.hasAttribute("data-srcset")){img.srcset=img.getAttribute("data-srcset");img.removeAttribute("data-srcset")}
        if(img.hasAttribute("data-src")){img.src=img.getAttribute("data-src");img.removeAttribute("data-src")}
        if(img.complete)resolve();
      });
      return pic._loading;
    }
    /* Each .bg is an automatic fading slideshow: a photo appears, stays for
       five seconds, then fades out while the next one fades in. There are no
       manual controls. Only visible sections cycle, so off-screen photos are
       not downloaded for nothing. */
    document.querySelectorAll(".bg").forEach(function(bg,n){
      var s=[].slice.call(bg.children); if(!s.length)return;
      var host=bg.parentNode,i=0,busy=false,visible=true;
      s[0].classList.add("on");
      if(s.length<2||calm)return;
      var vh=window.innerHeight||document.documentElement.clientHeight,rect=host.getBoundingClientRect();
      visible=rect.bottom>-200&&rect.top<vh+300;
      function advance(){
        if(busy||!visible||document.hidden)return;
        var j=(i+1)%s.length,pic=s[j];
        busy=true;
        load(pic).then(function(){
          s[i].classList.remove("on");
          i=j;
          pic.classList.add("on");
          busy=false;
        });
      }
      if("IntersectionObserver" in window){
        new IntersectionObserver(function(entries){
          entries.forEach(function(en){visible=en.isIntersecting});
        },{rootMargin:"200px 0px"}).observe(host);
      }else{
        visible=true;
      }
      setTimeout(function(){setInterval(advance,5000)},n*400);
    });
    /* The gallery is a horizontal reel. A second copy of the tiles is added so
       the right-to-left movement loops without a visible jump. Clones are
       hidden from screen readers and the keyboard; the originals stay usable. */
    var reel=document.getElementById("galleryReel"),track=document.getElementById("galleryTrack"),
        pauseBtn=document.getElementById("galleryPause");
    function sizeReel(){
      if(!reel||!track)return;
      var group=track.querySelector(".reelgroup");
      if(!group)return;
      var width=group.getBoundingClientRect().width;
      if(!width)return;
      track.style.setProperty("--reel-duration",Math.max(30,width/55).toFixed(1)+"s");
    }
    if(reel&&track&&!calm){
      var group=track.querySelector(".reelgroup");
      if(group&&group.children.length){
        var copy=group.cloneNode(true);
        copy.setAttribute("aria-hidden","true");
        [].slice.call(copy.querySelectorAll(".g")).forEach(function(g){
          g.setAttribute("aria-hidden","true");
          g.setAttribute("tabindex","-1");
        });
        track.appendChild(copy);
        sizeReel();
        reel.classList.add("is-reeling");
        if(pauseBtn)pauseBtn.hidden=false;
        if("IntersectionObserver" in window){
          new IntersectionObserver(function(entries){
            entries.forEach(function(entry){reel.classList.toggle("offscreen",!entry.isIntersecting)});
          },{rootMargin:"200px 0px"}).observe(reel);
        }
        window.addEventListener("resize",function(){setTimeout(sizeReel,200)});
        if(pauseBtn){
          pauseBtn.addEventListener("click",function(){
            var paused=reel.classList.toggle("paused");
            pauseBtn.setAttribute("aria-pressed",paused?"true":"false");
            pauseBtn.textContent=paused?"Play photos":"Pause photos";
          });
        }
      }
    }
    var tabs=document.querySelectorAll(".gallery .tab");
    tabs.forEach(function(t){t.addEventListener("click",function(){
      tabs.forEach(function(x){x.setAttribute("aria-pressed",x===t)});
      document.querySelectorAll(".gallery .g").forEach(function(g){
        g.classList.toggle("hide",t.dataset.f!=="all"&&g.dataset.c.split(" ").indexOf(t.dataset.f)<0);
      });
      if(reel&&reel.classList.contains("is-reeling")){
        reel.classList.remove("is-reeling");
        void track.offsetWidth;
        sizeReel();
        reel.classList.add("is-reeling");
      }
    })});
    var tiles=document.querySelectorAll(".g");
    var lb=document.getElementById("lb");
    if(lb&&lb.showModal){
      tiles.forEach(function(g){g.addEventListener("click",function(){
        var img=lb.querySelector(".lbimg"),cap=g.querySelector("span"),label=cap?cap.textContent:"";
        img.className="lbimg p-"+g.dataset.k;
        // The visible caption is also the accessible name for the enlarged photo.
        img.dataset.al0=label;
        img.setAttribute("aria-label",label);
        document.getElementById("lbc").textContent=label;
        lb.showModal();
      })});
      lb.addEventListener("click",function(e){if(e.target===lb||e.target.classList.contains("x"))lb.close()});
    }
  }catch(e){console.error("Aquamor gallery:",e)}
})();
