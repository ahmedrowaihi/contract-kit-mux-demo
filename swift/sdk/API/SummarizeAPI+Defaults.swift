import Foundation

public extension SummarizeAPI {
    /// POST /robots/v0/jobs/summarize
    func createSummarizeJob(
        body: CreateSummarizeJobRequest
    ) async throws -> SummarizeJobResponse {
        return try await self.createSummarizeJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/summarize
    func createSummarizeJobWithResponse(
        body: CreateSummarizeJobRequest
    ) async throws -> (SummarizeJobResponse, HTTPURLResponse) {
        return try await self.createSummarizeJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/summarize/{JOB_ID}
    func getSummarizeJob(
        JOBID: String
    ) async throws -> SummarizeJobResponse {
        return try await self.getSummarizeJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/summarize/{JOB_ID}
    func getSummarizeJobWithResponse(
        JOBID: String
    ) async throws -> (SummarizeJobResponse, HTTPURLResponse) {
        return try await self.getSummarizeJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
