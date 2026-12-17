1. Why did you choose a map instead of a slice?

I choose a map because every book and employee has a unique ID. Its easier to find an item by ID and check if it exists. A map also makes searching faster.

2. Why did you use pointer receivers?

I used pointer receivers when I needed to change original object. For example,when borrowing or returning a book, the IsBorrowed field needs to be updated.

3. How does interface dispatch work in your project?
In the Company package, I created an Employee interface with a GetDetails() method. Both FullTimeEmployee,PartTimeEmployee implement this method. it allows the company to work with different employee types through the same interface.

4. What would you change to preserve insertion order?

Go maps do not preserve insertion order. If I wanted to keep the original order, I would use a slice together with a map. The map would store the data, and the slice would keep the order of IDs.

5. What was your checkpoint and self-check?

I started by implementing the Library and Company packages and connecting them to the main menu. I tested adding books, borrowing and returning books, and adding employees. I also checked how the program handles duplicate IDs and invalid input. Shapes and Bank are still in progress and will be completed till tomorrows lesson