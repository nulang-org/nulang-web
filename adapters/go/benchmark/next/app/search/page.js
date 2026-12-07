import {search} from '../../search.mjs';
export const dynamic='force-dynamic';
export default async function Page({searchParams}){
 const {q=''}=await searchParams;
 let rows;try{rows=search(Array.isArray(q)?q[0]:q)}catch{return <p>Query too long</p>}
 return <><form action="/search" method="get"><label>Search <input name="q" maxLength={100}/></label><button>Search</button></form><section id="results">{rows.length?rows.map(x=><article key={x.Title}><h2>{x.Title}</h2><p>R$ {Math.floor(x.Price/100)},{String(x.Price%100).padStart(2,'0')}</p></article>):<p>No results</p>}</section></>
}
