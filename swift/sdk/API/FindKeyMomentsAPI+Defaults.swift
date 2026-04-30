import Foundation

public extension FindKeyMomentsAPI {
    /// POST /robots/v0/jobs/find-key-moments
    func createFindKeyMomentsJob(
        body: CreateFindKeyMomentsJobRequest
    ) async throws -> FindKeyMomentsJobResponse {
        return try await self.createFindKeyMomentsJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/find-key-moments
    func createFindKeyMomentsJobWithResponse(
        body: CreateFindKeyMomentsJobRequest
    ) async throws -> (FindKeyMomentsJobResponse, HTTPURLResponse) {
        return try await self.createFindKeyMomentsJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/find-key-moments/{JOB_ID}
    func getFindKeyMomentsJob(
        JOBID: String
    ) async throws -> FindKeyMomentsJobResponse {
        return try await self.getFindKeyMomentsJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/find-key-moments/{JOB_ID}
    func getFindKeyMomentsJobWithResponse(
        JOBID: String
    ) async throws -> (FindKeyMomentsJobResponse, HTTPURLResponse) {
        return try await self.getFindKeyMomentsJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
