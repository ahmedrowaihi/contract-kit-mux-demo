import Foundation

public extension TranslateCaptionsAPI {
    /// POST /robots/v0/jobs/translate-captions
    func createTranslateCaptionsJob(
        body: CreateTranslateCaptionsJobRequest
    ) async throws -> TranslateCaptionsJobResponse {
        return try await self.createTranslateCaptionsJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/translate-captions
    func createTranslateCaptionsJobWithResponse(
        body: CreateTranslateCaptionsJobRequest
    ) async throws -> (TranslateCaptionsJobResponse, HTTPURLResponse) {
        return try await self.createTranslateCaptionsJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/translate-captions/{JOB_ID}
    func getTranslateCaptionsJob(
        JOBID: String
    ) async throws -> TranslateCaptionsJobResponse {
        return try await self.getTranslateCaptionsJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/translate-captions/{JOB_ID}
    func getTranslateCaptionsJobWithResponse(
        JOBID: String
    ) async throws -> (TranslateCaptionsJobResponse, HTTPURLResponse) {
        return try await self.getTranslateCaptionsJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
