function sidebarmenu() {
		let sidebar = document.getElementsByClassName('sidebar')[0];
		let computedSidebar = window.getComputedStyle(sidebar);
		let maincontent = document.getElementsByClassName('main-content')[0];
		let computedMaincontent = window.getComputedStyle(maincontent);

		if (computedSidebar.display === 'none') {
				sidebar.classList.toggle('showflex');
				sidebar.classList.toggle('fadeinfast');
				document.getElementsByClassName('main-content')[0].classList.toggle('hide');
		} else {
				
				if (computedMaincontent.display === 'none') {
					sidebar.classList.toggle('showflex');
					document.getElementsByClassName('main-content')[0].classList.toggle('hide');
				}
		}
}

function hide() {
		document.getElementsByClassName('alert')[0].classList.toggle('hide');
};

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
	const sections = mainContent.querySelectorAll("section");
	const navLinks = document.querySelectorAll("nav a");

	const observerOptions = {
		root: mainContent, // set the scroll container as the root
		rootMargin: '0px 0px -70% 0px', // adjust as needed
		threshold: 0
	};

	const observer = new IntersectionObserver((entries) => {
		// Filter out entries that are not intersecting
		const visibleEntries = entries.filter(entry => entry.isIntersecting);

		if (visibleEntries.length) {
			// Determine the most visible section by comparing intersection ratios.
			const mostVisible = visibleEntries.reduce((prev, curr) =>
				(curr.intersectionRatio > prev.intersectionRatio ? curr : prev)
			);
			const activeId = mostVisible.target.getAttribute("id");

			navLinks.forEach(link => {
				link.classList.toggle("active", link.getAttribute("href") === "#" + activeId);
			});
		}
	}, observerOptions);

	// Start observing each section within the main content
	sections.forEach(section => {
		observer.observe(section);
	});
});

document.addEventListener("DOMContentLoaded", function () {
	// Assume this is your scroll container (the main content area)
	const mainContent = document.querySelector('.main-content');
	const sections = mainContent.querySelectorAll("box-table");
	const navLinks = document.querySelectorAll("nav .subnav a");

	const observerOptions = {
		root: mainContent, // set the scroll container as the root
		rootMargin: '0px 0px -70% 0px', // adjust as needed
		threshold: 0
	};

	const observer = new IntersectionObserver((entries) => {
		// Filter out entries that are not intersecting
		const visibleEntries = entries.filter(entry => entry.isIntersecting);

		if (visibleEntries.length) {
			// Determine the most visible section by comparing intersection ratios.
			const mostVisible = visibleEntries.reduce((prev, curr) =>
				(curr.intersectionRatio > prev.intersectionRatio ? curr : prev)
			);
			const activeId = mostVisible.target.getAttribute("id");

			navLinks.forEach(link => {
				link.classList.toggle("active", link.getAttribute("href") === "#" + activeId);
			});
			setTimeout(scrollToActive, 50);
		}
	}, observerOptions);

	// Start observing each section within the main content
	sections.forEach(section => {
		observer.observe(section);
	});
});

document.addEventListener("DOMContentLoaded", function () {
	// Assume this is your scroll container (the main content area)
	const mainContent = document.querySelector('.main-content');
	const sections = mainContent.querySelectorAll(".divider");
	const navLinks = document.querySelectorAll("nav .subnav a");

	const observerOptions = {
		root: mainContent, // set the scroll container as the root
		rootMargin: '0px 0px -70% 0px', // adjust as needed
		threshold: 0
	};

	const observer = new IntersectionObserver((entries) => {
		// Filter out entries that are not intersecting
		const visibleEntries = entries.filter(entry => entry.isIntersecting);

		if (visibleEntries.length) {
			// Determine the most visible section by comparing intersection ratios.
			const mostVisible = visibleEntries.reduce((prev, curr) =>
				(curr.intersectionRatio > prev.intersectionRatio ? curr : prev)
			);
			const activeId = mostVisible.target.getAttribute("id");

			navLinks.forEach(link => {
				link.classList.toggle("active", link.getAttribute("href") === "#" + activeId);
			});
			setTimeout(scrollToActive, 50);
		}
	}, observerOptions);

	// Start observing each section within the main content
	sections.forEach(section => {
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
      thumbNode.src = 'https://i.ytimg.com/vi_webp/ID/maxresdefault.webp'.replace('ID', videoId);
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