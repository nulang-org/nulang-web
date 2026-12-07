import rows from './fixtures.json' with {type:'json'};
export function search(raw=''){const q=raw.trim().toLowerCase();if(Buffer.byteLength(q)>100)throw new Error('Query too long');return rows.filter(x=>x.Price>0&&x.Title.toLowerCase().includes(q)).slice(0,50)}
