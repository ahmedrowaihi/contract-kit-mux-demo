import Foundation

public protocol SummarizeAPI {
    /// POST /robots/v0/jobs/summarize
    func createSummarizeJob(
        body: CreateSummarizeJobRequest,
        options: RequestOptions
    ) async throws -> SummarizeJobResponse

    /// POST /robots/v0/jobs/summarize
    func createSummarizeJobWithResponse(
        body: CreateSummarizeJobRequest,
        options: RequestOptions
    ) async throws -> (SummarizeJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/summarize/{JOB_ID}
    func getSummarizeJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> SummarizeJobResponse

    /// GET /robots/v0/jobs/summarize/{JOB_ID}
    func getSummarizeJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (SummarizeJobResponse, HTTPURLResponse)
}
