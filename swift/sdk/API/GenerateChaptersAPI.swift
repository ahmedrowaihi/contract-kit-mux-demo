import Foundation

public protocol GenerateChaptersAPI {
    /// POST /robots/v0/jobs/generate-chapters
    func createGenerateChaptersJob(
        body: CreateGenerateChaptersJobRequest,
        options: RequestOptions
    ) async throws -> GenerateChaptersJobResponse

    /// POST /robots/v0/jobs/generate-chapters
    func createGenerateChaptersJobWithResponse(
        body: CreateGenerateChaptersJobRequest,
        options: RequestOptions
    ) async throws -> (GenerateChaptersJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/generate-chapters/{JOB_ID}
    func getGenerateChaptersJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> GenerateChaptersJobResponse

    /// GET /robots/v0/jobs/generate-chapters/{JOB_ID}
    func getGenerateChaptersJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (GenerateChaptersJobResponse, HTTPURLResponse)
}
