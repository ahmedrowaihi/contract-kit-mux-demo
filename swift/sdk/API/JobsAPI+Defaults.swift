import Foundation

public extension JobsAPI {
    /// GET /robots/v0/jobs
    func listJobs(
        workflow: ListJobs_Param_Workflow? = nil,
        status: Any? = nil,
        assetId: String? = nil,
        limit: Int? = nil,
        page: Int? = nil
    ) async throws -> ListJobsResponse {
        return try await self.listJobs(workflow: workflow, status: status, assetId: assetId, limit: limit, page: page, options: RequestOptions())
    }

    /// GET /robots/v0/jobs
    func listJobsWithResponse(
        workflow: ListJobs_Param_Workflow? = nil,
        status: Any? = nil,
        assetId: String? = nil,
        limit: Int? = nil,
        page: Int? = nil
    ) async throws -> (ListJobsResponse, HTTPURLResponse) {
        return try await self.listJobsWithResponse(workflow: workflow, status: status, assetId: assetId, limit: limit, page: page, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/{JOB_ID}/cancel
    func cancelJob(
        JOBID: String
    ) async throws -> CancelJobResponse {
        return try await self.cancelJob(JOBID: JOBID, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/{JOB_ID}/cancel
    func cancelJobWithResponse(
        JOBID: String
    ) async throws -> (CancelJobResponse, HTTPURLResponse) {
        return try await self.cancelJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
