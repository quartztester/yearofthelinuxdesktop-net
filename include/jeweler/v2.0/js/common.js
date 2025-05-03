function sidebarmenu() {
    document.getElementsByClassName('mainmenu')[0].classList.toggle('showflex');
    document.getElementsByClassName('mainmenu')[0].classList.toggle('fadeinfast');
    document.getElementsByClassName('topmenu')[0].classList.toggle('open');
    document.getElementsByClassName('home')[0].classList.toggle('hide');
    document.getElementsById('footer')[0].classList.toggle('hide');
};

function hide() {
    document.getElementsByClassName('alert')[0].classList.toggle('hide');
};
