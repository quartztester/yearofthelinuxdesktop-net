function sidebarmenu() {
    document.getElementsByClassName('mainmenu')[0].classList.toggle('showflex');
    document.getElementsByClassName('mainmenu')[0].classList.toggle('fadeinfast');
    document.getElementsByClassName('topmenu')[0].classList.toggle('open');
    document.getElementsByClassName('home')[0].classList.toggle('hide');
    document.getElementsByClassName('footer')[0].classList.toggle('hide');
};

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
