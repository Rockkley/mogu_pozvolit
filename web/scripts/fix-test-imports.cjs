const fs = require('fs');
const path = require('path');
const root = path.resolve('.test-dist');
function walk(dir){
    for (const name of fs.readdirSync(dir)){
        const p=path.join(dir,name); const st=fs.statSync(p);
        if(st.isDirectory()) walk(p); else if(p.endsWith('.js')) fix(p);
    }
}
function fix(file){
    let s=fs.readFileSync(file,'utf8');
    s=s.replace(/(from\s+['"])(\.{1,2}\/[^'"]+)(['"])/g,(m,a,sp,b)=>{
        if(/\.(js|json|css|scss|webp|png|svg)$/.test(sp)) return m;
        return a+sp+'.js'+b;
    });
    s=s.replace(/(import\s*\(\s*['"])(\.{1,2}\/[^'"]+)(['"]\s*\))/g,(m,a,sp,b)=>{
        if(/\.(js|json|css|scss|webp|png|svg)$/.test(sp)) return m;
        return a+sp+'.js'+b;
    });
    fs.writeFileSync(file,s);
}
walk(root);
