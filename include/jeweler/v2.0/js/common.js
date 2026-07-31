function sidebarmenu() {
		let sidebar = document.getElementsByClassName('sidebar')[0];
		let computedSidebar = window.getComputedStyle(sidebar);
		let maincontent = document.getElementsByClassName('main-content')[0];
		let computedMaincontent = window.getComputedStyle(maincontent);
		let menuButton = document.querySelector('.menu-button');

		if (computedSidebar.display === 'none') {
				sidebar.classList.toggle('showflex');
				sidebar.classList.toggle('fadeinfast');
				document.getElementsByClassName('main-content')[0].classList.toggle('hide');
				if (menuButton) menuButton.setAttribute('aria-expanded', 'true');
		} else {

				if (computedMaincontent.display === 'none') {
					sidebar.classList.toggle('showflex');
					document.getElementsByClassName('main-content')[0].classList.toggle('hide');
					if (menuButton) menuButton.setAttribute('aria-expanded', 'false');
				}
		}
}

let copy = (textId) => {
	const text = document.getElementById(textId).value;
	navigator.clipboard.writeText(text)
		.then(() => {
			console.log("Text copied to clipboard");
		})
		.catch((err) => {
			console.error("Failed to copy text: ", err);
		});
};

let playVid = (vidId) => {
	const vid = document.getElementById(vidId);
	vid.play();
};

function scrollToActive() {
  const activeItem = document.querySelector('.subnav a.active');
  if (activeItem) {
    // This scrolls the active item into view inside its scrollable parent (.subnav)
    activeItem.scrollIntoView({ behavior: "smooth", block: "nearest" });
  }
}



document.addEventListener("DOMContentLoaded", function () {
	// Assume this is your scroll container (the main content area)
	const mainContent = document.querySelector('.main-content');
	const navLinks = document.querySelectorAll("nav a");
	const subNavLinks = document.querySelectorAll("nav .subnav a");

	const observerOptions = {
		root: mainContent, // set the scroll container as the root
		rootMargin: '0px 0px -70% 0px', // adjust as needed
		threshold: 0
	};

	const observer = new IntersectionObserver((entries) => {
		// Filter out entries that are not intersecting
		const visibleEntries = entries.filter(entry => entry.isIntersecting);

		if (visibleEntries.length) {
			// Sections drive the top-level nav links; box-tables and dividers drive the subnav links.
			const groups = [
				{ entries: visibleEntries.filter(entry => entry.target.tagName === 'SECTION'), links: navLinks },
				{ entries: visibleEntries.filter(entry => entry.target.tagName !== 'SECTION'), links: subNavLinks }
			];

			groups.forEach(group => {
				if (!group.entries.length) {
					return;
				}
				// Determine the most visible target by comparing intersection ratios.
				const mostVisible = group.entries.reduce((prev, curr) =>
					(curr.intersectionRatio > prev.intersectionRatio ? curr : prev)
				);
				const activeId = mostVisible.target.getAttribute("id");

				group.links.forEach(link => {
					link.classList.toggle("active", link.getAttribute("href") === "#" + activeId);
				});
				if (group.links === subNavLinks) {
					setTimeout(scrollToActive, 50);
				}
			});
		}
	}, observerOptions);

	// Start observing each section, box-table, and divider within the main content
	mainContent.querySelectorAll("section, box-table, .divider").forEach(section => {
		observer.observe(section);
	});
});



  /*
   * Light YouTube Embeds by @labnol
   * Credit: https://www.labnol.org/
   */

  function labnolIframe(div) {
    var iframe = document.createElement('iframe');
    iframe.setAttribute('src', 'https://www.youtube.com/embed/' + div.dataset.id + '?autoplay=1');
    iframe.setAttribute('frameborder', '0');
    iframe.setAttribute('allowfullscreen', '1');
    iframe.setAttribute('allow', 'accelerometer; autoplay; encrypted-media; gyroscope; picture-in-picture; web-share');
    div.parentNode.replaceChild(iframe, div);
  }

  function initYouTubeVideos() {
    var playerElements = document.querySelectorAll('.youtube-player');
    for (var n = 0; n < playerElements.length; n++) {
      var videoId = playerElements[n].dataset.id;
      var div = document.createElement('div');
      div.setAttribute('data-id', videoId);
      var thumbNode = document.createElement('img');
      // Poster fallback chain: some videos have no maxres thumbnail, so degrade
      // to hqdefault.jpg and then mqdefault.jpg. YouTube answers a missing
      // thumbnail with HTTP 404 *and* a decodable 120x90 placeholder body,
      // which the browser renders without firing onerror — so the chain also
      // advances when the loaded image is placeholder-sized.
      let thumbUrls = [
        'https://i.ytimg.com/vi_webp/ID/maxresdefault.webp'.replace('ID', videoId),
        'https://i.ytimg.com/vi/ID/hqdefault.jpg'.replace('ID', videoId),
        'https://i.ytimg.com/vi/ID/mqdefault.jpg'.replace('ID', videoId)
      ];
      thumbNode.onerror = thumbNode.onload = function (event) {
        // 'this' is the img that fired the event (thumbNode is a shared 'var'
        // across loop iterations, so the handler must not close over it).
        if (event.type === 'load' && this.naturalWidth > 120) {
          // Real poster loaded — keep it and stop the chain.
          this.onerror = this.onload = null;
          return;
        }
        if (thumbUrls.length) {
          this.src = thumbUrls.shift();
        } else {
          this.onerror = this.onload = null;
        }
      };
      thumbNode.src = thumbUrls.shift();
      div.appendChild(thumbNode);
      var playButton = document.createElement('div');
      playButton.setAttribute('class', 'play');
      div.appendChild(playButton);
      div.onclick = function () {
        labnolIframe(this);
      };
      playerElements[n].appendChild(div);
    }
  }

  document.addEventListener('DOMContentLoaded', initYouTubeVideos);
