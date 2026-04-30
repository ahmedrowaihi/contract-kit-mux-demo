import Foundation

public extension GenerateChaptersAPI {
    /// POST /robots/v0/jobs/generate-chapters
    func createGenerateChaptersJob(
        body: CreateGenerateChaptersJobRequest
    ) async throws -> GenerateChaptersJobResponse {
        return try await self.createGenerateChaptersJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/generate-chapters
    func createGenerateChaptersJobWithResponse(
        body: CreateGenerateChaptersJobRequest
    ) async throws -> (GenerateChaptersJobResponse, HTTPURLResponse) {
        return try await self.createGenerateChaptersJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/generate-chapters/{JOB_ID}
    func getGenerateChaptersJob(
        JOBID: String
    ) async throws -> GenerateChaptersJobResponse {
        return try await self.getGenerateChaptersJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/generate-chapters/{JOB_ID}
    func getGenerateChaptersJobWithResponse(
        JOBID: String
    ) async throws -> (GenerateChaptersJobResponse, HTTPURLResponse) {
        return try await self.getGenerateChaptersJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
