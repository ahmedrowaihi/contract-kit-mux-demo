import Foundation

public protocol JobsAPI {
    /// GET /robots/v0/jobs
    func listJobs(
        workflow: ListJobs_Param_Workflow?,
        status: Any?,
        assetId: String?,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ) async throws -> ListJobsResponse

    /// GET /robots/v0/jobs
    func listJobsWithResponse(
        workflow: ListJobs_Param_Workflow?,
        status: Any?,
        assetId: String?,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ) async throws -> (ListJobsResponse, HTTPURLResponse)

    /// POST /robots/v0/jobs/{JOB_ID}/cancel
    func cancelJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> CancelJobResponse

    /// POST /robots/v0/jobs/{JOB_ID}/cancel
    func cancelJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (CancelJobResponse, HTTPURLResponse)
}
