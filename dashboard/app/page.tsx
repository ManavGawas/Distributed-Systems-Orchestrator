import { Pool } from 'pg';
import { revalidatePath } from 'next/cache';

const pool = new Pool({
  connectionString: 'postgresql://admin:password@127.0.0.1:5433/syncora_flow',
});

export const dynamic = 'force-dynamic';

export default async function Dashboard() {
  // 1. THE SERVER ACTION: This runs securely on the backend when the button is clicked
  async function dispatchTask() {
    'use server';
    
    // We use the same workflow ID we seeded earlier
    const workflowId = '3c7ffe87-e3b9-46af-a5d4-a78bdf8bb8cd';
    
    // Generate a random amount so we can see different tasks being processed
    const randomAmount = Math.floor(Math.random() * 90000) + 10000;
    const payload = JSON.stringify({ customer: "syncora_corp", amount: randomAmount });

    await pool.query(`
      INSERT INTO tasks (workflow_id, task_type, payload) 
      VALUES ($1, 'charge_card', $2)
    `, [workflowId, payload]);

    // Tell Next.js to refresh the page data instantly
    revalidatePath('/');
  }

  // 2. Fetch the current state of the database
  const query = `
    SELECT t.id, w.name as workflow_name, t.task_type, t.status, t.worker_id, t.payload, t.updated_at
    FROM tasks t
    JOIN workflows w ON t.workflow_id = w.id
    ORDER BY t.updated_at DESC
  `;
  const { rows: tasks } = await pool.query(query);

  return (
    <main className="min-h-screen bg-gray-950 text-gray-200 p-10 font-sans">
      <div className="max-w-6xl mx-auto">
        <header className="mb-10 border-b border-gray-800 pb-6 flex justify-between items-end">
          <div>
            <h1 className="text-3xl font-bold text-white tracking-tight">Syncora Flow</h1>
            <p className="text-sm text-gray-500 mt-1">Distributed Task Orchestration Engine</p>
          </div>
          
          {/* THE NEW INJECTION BUTTON */}
          <div className="flex flex-col items-end gap-4">
            <div className="flex items-center gap-3">
              <span className="flex h-3 w-3">
                <span className="animate-ping absolute inline-flex h-3 w-3 rounded-full bg-emerald-400 opacity-75"></span>
                <span className="relative inline-flex rounded-full h-3 w-3 bg-emerald-500"></span>
              </span>
              <span className="text-sm font-medium text-emerald-500">Engine Online</span>
            </div>
            
            <form action={dispatchTask}>
              <button 
                type="submit" 
                className="bg-blue-600 hover:bg-blue-500 text-white px-4 py-2 rounded-md text-sm font-medium transition-colors shadow-lg shadow-blue-500/20"
              >
                + Trigger New Payment Task
              </button>
            </form>
          </div>
        </header>

        <div className="bg-gray-900 border border-gray-800 rounded-lg overflow-hidden shadow-2xl">
          <table className="w-full text-left text-sm">
            <thead className="bg-gray-950 text-gray-400 border-b border-gray-800">
              <tr>
                <th className="px-6 py-4 font-medium">Task ID</th>
                <th className="px-6 py-4 font-medium">Amount</th>
                <th className="px-6 py-4 font-medium">Type</th>
                <th className="px-6 py-4 font-medium">Status</th>
                <th className="px-6 py-4 font-medium">Assigned Worker</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-800">
              {tasks.map((task) => (
                <tr key={task.id} className="hover:bg-gray-800/50 transition-colors">
                  <td className="px-6 py-4 font-mono text-xs text-gray-500">{task.id.split('-')[0]}...</td>
                  <td className="px-6 py-4 font-medium text-gray-300">
                    ${task.payload?.amount?.toLocaleString() || 'N/A'}
                  </td>
                  <td className="px-6 py-4">
                    <span className="bg-blue-500/10 text-blue-400 border border-blue-500/20 px-2 py-1 rounded text-xs">
                      {task.task_type}
                    </span>
                  </td>
                  <td className="px-6 py-4">
                    <span className={`px-2 py-1 rounded text-xs font-medium border ${
                      task.status === 'completed' ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20' : 
                      task.status === 'processing' ? 'bg-amber-500/10 text-amber-400 border-amber-500/20' : 
                      'bg-gray-500/10 text-gray-400 border-gray-500/20'
                    }`}>
                      {task.status.toUpperCase()}
                    </span>
                  </td>
                  <td className="px-6 py-4 font-mono text-xs text-gray-500">
                    {task.worker_id || 'Unassigned'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </main>
  );
}