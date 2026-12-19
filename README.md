https://github.com/patterniha/Xray-core/pull/7


    "sockopt": { "dialMode": "Decoy222.domain.com" }


    Decoy222.[strict.][hello|swap|hex|get|post|embed.][1..255|ipopt|md5.]<name or hex>

name = domain

strict = close connection if sth goes wrong



windows

    normal way (no admin) : 
    needs windows 10 1703 or newer . 
    windows only lets two new connections do this at the same time , 
    the rest wait their turn . 
    so use sth that keeps few connections open (xhttp , mux)

    admin way : 
    put WinDivert.dll and WinDivert64.sys (official windivert 2.2.2 , x64 folder) 
    next to xray.exe and run xray as administrator 


method = what it sees (default hello)

    hello (clienthello): a separate ClientHello for the given sni

    swap (fullhello): your own ClientHello, whole, with the sni replaced


    get: GET /  (before tls )  

    post : POST /api  


    embed [experimental] :  messing around with Private use TLS extension IDs


    hex  = dont worry about it lol 

drop = how the decoy dies before the server (default: measured)

    nothing  n-2 (auto)


    1..255    num ttl
    
    ipopt    noop ip header
    
    md5      tcp md5 sign . if supported

examples

    Decoy222.hcaptcha.com (Decoy222.auto.hcaptcha.com)
    Decoy222.get.chess.com



to check a dialMode from the terminal:

    xray tls decoy222 [-addr <ip:port>] <dialMode>
    xray tls decoy222 -hex <text>

    (hex format)


    $ xray tls decoy222 -addr 1.1.1.1:443 post.chess.com
    dialMode: valid
    strict: false
    method: post
    drop: auto
    decoy name: chess.com
    hop: 13
    auto ttl: 11
