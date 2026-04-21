Terminate a background shell process by ID; shell ID becomes invalid after killing.

<usage>
- Provide the shell ID returned from a background bash execution
- Cancels the running process and cleans up resources
</usage>

<features>
- Stop long-running background processes
- Clean up completed background shells
- Immediately terminates the process
</features>

<errors>
- `session not found` → Shell ID is invalid or process already exited → The job has already completed or been cleaned up. No action needed.
- `failed to terminate` → Process could not be stopped → The process may have already exited. Try `job_output` to check final state.
</errors>

<tips>
- Use this when you need to stop a background process
- The process is terminated immediately (similar to SIGTERM)
- After killing, the shell ID becomes invalid
</tips>
