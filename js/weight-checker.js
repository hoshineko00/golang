function saveData(){

    localStorage.setItem(
        "tokanData",
        document.getElementById("tokan").value
    );

    localStorage.setItem(
        "totoData",
        document.getElementById("toto").value
    );

}

function proses(text){

    let atasMap = {};
    let bawahMap = {};
    let total = 0;

    if(!text.trim()){
        return {
            atas: [],
            bawah: [],
            total: 0
        };
    }

    let lines = text.trim().split(/\n/);

    for(let line of lines){

        line = line.trim();

        if(!line) continue;

        let p = line.split(/\s+/);

        if(p.length < 2) continue;

        let berat = parseFloat(p[0]);
        let jumlah = parseInt(p[1]);

        if(isNaN(berat) || isNaN(jumlah))
            continue;

        total += jumlah;

        let key = berat.toFixed(1);

        if(berat >= 12.5){

            atasMap[key] =
                (atasMap[key] || 0) + jumlah;

        }else if(berat <= 12.1){

            bawahMap[key] =
                (bawahMap[key] || 0) + jumlah;

        }
    }

    let atas = Object.entries(atasMap)
        .map(([berat,jumlah]) => ({
            berat,
            jumlah
        }))
        .sort((a,b)=>
            parseFloat(a.berat)-parseFloat(b.berat)
        );

    let bawah = Object.entries(bawahMap)
        .map(([berat,jumlah]) => ({
            berat,
            jumlah
        }))
        .sort((a,b)=>
            parseFloat(b.berat)-parseFloat(a.berat)
        );

    return {
        atas,
        bawah,
        total
    };
}

function buatBaris(data){

    return data
        .map(x => `(${x.berat}kg→${x.jumlah}個)`)
        .join("、");

}

function generate(){

    const tokan =
        proses(document.getElementById("tokan").value);

    const toto =
        proses(document.getElementById("toto").value);

    const grandTotal =
        tokan.total + toto.total;

    const produkTerisi =
        (tokan.total > 0 ? 1 : 0) +
        (toto.total > 0 ? 1 : 0);

    document.getElementById("tokanTotal").textContent =
        tokan.total;

    document.getElementById("totoTotal").textContent =
        toto.total;

    document.getElementById("grandTotal").textContent =
        grandTotal;

    if(grandTotal === 0){

        document.getElementById("hasil").textContent =
            "";

        return;
    }

    let hasil = [];

    hasil.push("重量チェッカー落下数");
    hasil.push("");

    if(tokan.total > 0){

        if(tokan.atas.length){

            hasil.push(
                "トーカン㊤  " + "{　" + buatBaris(tokan.atas) + "　}"
            );

        }

        if(tokan.bawah.length){

            hasil.push(
                "トーカン㊦  " + "{　" + buatBaris(tokan.bawah) + "　}"
            );

        }

        if(produkTerisi > 1){

            hasil.push(
                `\nトーカン合計　${tokan.total}個`
            );

        }

        hasil.push("\n");

    }

    if(toto.total > 0){

        if(toto.atas.length){

            hasil.push(
                "トート㊤  " + "{　" + buatBaris(toto.atas) + "　}"
            );

        }

        if(toto.bawah.length){

            hasil.push(
                "トート㊦  " + "{　" + buatBaris(toto.bawah) + "　}"
            );

        }

        if(produkTerisi > 1){

            hasil.push(
                `\nトート合計　${toto.total}個`
            );

        }

        hasil.push("\n");

    }

    if(produkTerisi > 1){

        hasil.push(
            `総計　${grandTotal}個`
        );

    }else{

        hasil.push(
            `合計　${grandTotal}個`
        );

    }

    document.getElementById("hasil").textContent =
        hasil.join("\n");

}

function copyResult(){

    navigator.clipboard.writeText(
        document.getElementById("hasil").textContent
    );

    showToast("コピーしました");
}

async function copyAndSave(){

    const hasil =
        document.getElementById("hasil").textContent;

    if(!hasil.trim()){
        showToast("データなし");
        return;
    }

    await navigator.clipboard.writeText(hasil);

    await fetch("/save",{
        method:"POST",
        headers:{
            "Content-Type":
            "application/x-www-form-urlencoded"
        },
        body:
        "hasil="+encodeURIComponent(hasil)
    });

    showToast("コピー＆保存しました");
}

function clearAll(){

    document.getElementById("tokan").value="";
    document.getElementById("toto").value="";

    localStorage.removeItem("tokanData");
    localStorage.removeItem("totoData");

    generate();

}

async function hapusData(id){

    if(
        !confirm(
            "履歴を削除します。よろしいですか？"
        )
    ){
        return;
    }

    const response = await fetch(
        "/delete",
        {
            method: "POST",
            headers: {
                "Content-Type":
                "application/x-www-form-urlencoded"
            },
            body: "id=" + encodeURIComponent(id)
        }
    );

    if(response.ok){
        location.reload();
    }else{
        alert("削除失敗");
    }

}

function togglePreview(id){

    const preview =
        document.getElementById(
            "preview-" + id
        );

    if(preview.style.display === "none"){

        preview.style.display = "block";

    }else{

        preview.style.display = "none";

    }

}


document.addEventListener(
    "DOMContentLoaded",
    ()=>{

        document.getElementById("tokan").value =
            localStorage.getItem("tokanData")
            || "";

        document.getElementById("toto").value =
            localStorage.getItem("totoData")
            || "";

        document
        .getElementById("tokan")
        .addEventListener("input",()=>{

            saveData();
            generate();

        });

        document
        .getElementById("toto")
        .addEventListener("input",()=>{

            saveData();
            generate();

        });

        generate();

    }
);